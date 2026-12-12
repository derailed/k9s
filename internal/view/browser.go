// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/derailed/k9s/internal"
	"github.com/derailed/k9s/internal/client"
	"github.com/derailed/k9s/internal/config/data"
	"github.com/derailed/k9s/internal/dao"
	"github.com/derailed/k9s/internal/model"
	"github.com/derailed/k9s/internal/model1"
	"github.com/derailed/k9s/internal/slogs"
	"github.com/derailed/k9s/internal/ui"
	"github.com/derailed/k9s/internal/ui/dialog"
	"github.com/derailed/k9s/internal/view/cmd"
	"github.com/derailed/tcell/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/sets"
)

// Browser represents a generic resource browser.
type Browser struct {
	*Table

	namespaces    map[int]string
	meta          *metav1.APIResource
	accessor      dao.Accessor
	contextFn     ContextFunc
	cancelFn      context.CancelFunc
	mx            sync.RWMutex
	updating      bool
	actionsLoaded atomic.Bool
	firstView     atomic.Int32

	// Live filtering: re-filter rows already in memory as the user types,
	// instead of reloading the whole model when the filter is accepted.
	filterMx     sync.Mutex
	filterTimer  *time.Timer
	loadedLabels string // label selector the model data was last reloaded with
}

// liveFilterDelay debounces live filtering so a burst of keystrokes
// (paste, fast typing) costs one re-render instead of one per key.
const liveFilterDelay = 30 * time.Millisecond

// NewBrowser returns a new browser.
func NewBrowser(gvr *client.GVR) ResourceViewer {
	return &Browser{
		Table: NewTable(gvr),
	}
}

func (b *Browser) setUpdating(f bool) {
	b.mx.Lock()
	defer b.mx.Unlock()
	b.updating = f
}

func (b *Browser) getUpdating() bool {
	b.mx.RLock()
	defer b.mx.RUnlock()
	return b.updating
}

// SetCommand sets the current command.
func (b *Browser) SetCommand(i *cmd.Interpreter) {
	b.GetTable().SetCommand(i)
}

// Init watches all running pods in given namespace.
func (b *Browser) Init(ctx context.Context) error {
	var err error

	b.meta, err = dao.MetaAccess.MetaFor(b.GVR())
	if err != nil {
		return err
	}
	colorerFn := model1.DefaultColorer
	if r, ok := model.Registry[b.GVR()]; ok && r.Renderer != nil {
		colorerFn = r.Renderer.ColorerFunc()
	}
	b.GetTable().SetColorerFn(colorerFn)

	if e := b.Table.Init(ctx); e != nil {
		return e
	}
	ns := client.CleanseNamespace(b.app.Config.ActiveNamespace())
	if dao.IsK8sMeta(b.meta) && b.app.ConOK() {
		if _, e := b.app.factory.CanForResource(ns, b.GVR(), client.ListAccess); e != nil {
			return e
		}
	}
	if b.App().IsRunning() {
		b.app.CmdBuff().Reset()
	}
	b.SetReadOnly(b.app.Config.IsReadOnly())
	b.SetNoIcon(b.app.Config.K9s.UI.NoIcons)
	b.SetFullGVR(b.app.Config.K9s.UI.UseFullGVRTitle)

	b.bindKeys(b.Actions())
	for _, f := range b.bindKeysFn {
		f(b.Actions())
	}
	b.accessor, err = dao.AccessorFor(b.app.factory, b.GVR())
	if err != nil {
		return err
	}

	b.setNamespace(ns)
	row, _ := b.GetSelection()
	if row == 0 && b.GetRowCount() > 0 {
		b.Select(1, 0)
	}
	b.GetModel().SetRefreshRate(b.App().Config.K9s.RefreshDuration())

	b.CmdBuff().SetSuggestionFn(b.suggestFilter())

	return nil
}

// InCmdMode checks if prompt is active.
func (b *Browser) InCmdMode() bool {
	return b.CmdBuff().InCmdMode()
}

func (b *Browser) suggestFilter() model.SuggestionFunc {
	return func(s string) (entries sort.StringSlice) {
		if s == "" {
			if b.App().filterHistory.Empty() {
				return
			}
			return b.App().filterHistory.List()
		}

		for _, h := range b.App().filterHistory.List() {
			if s == h {
				continue
			}
			if strings.HasPrefix(h, s) {
				entries = append(entries, strings.Replace(h, s, "", 1))
			}
		}
		return
	}
}

func (b *Browser) bindKeys(aa *ui.KeyActions) {
	aa.Bulk(ui.KeyMap{
		tcell.KeyEscape: ui.NewSharedKeyAction("Filter Reset", b.resetCmd, false),
		ui.KeyQ:         ui.NewSharedKeyAction("Filter Reset", b.resetCmd, false),
		tcell.KeyEnter:  ui.NewSharedKeyAction("Filter", b.filterCmd, false),
		tcell.KeyHelp:   ui.NewSharedKeyAction("Help", b.helpCmd, false),
	})
}

// SetInstance sets a single instance view.
func (b *Browser) SetInstance(path string) {
	b.GetModel().SetInstance(path)
}

// Start initializes browser updates.
func (b *Browser) Start() {
	ns := b.app.Config.ActiveNamespace()
	if n := b.GetModel().GetNamespace(); !client.IsClusterScoped(n) {
		ns = n
	}
	if err := b.app.switchNS(ns); err != nil {
		slog.Error("Unable to switch namespace", slogs.Error, err)
	}

	b.Stop()
	b.firstView.Store(0) // Reset first view counter on each start
	b.actionsLoaded.Store(false)
	b.GetModel().AddListener(b)
	b.Table.Start()
	b.CmdBuff().AddListener(b)
	b.loadedLabels = labelsString(b.GetModel().GetLabelSelector())
	if err := b.GetModel().Watch(b.prepareContext()); err != nil {
		go func() {
			time.Sleep(500 * time.Millisecond)
			b.app.QueueUpdateDraw(func() {
				b.App().Flash().Errf("Watcher failed for %s -- %s", b.GVR(), err)
			})
		}()
	}
}

// Stop terminates browser updates.
func (b *Browser) Stop() {
	b.mx.Lock()
	if b.cancelFn != nil {
		b.cancelFn()
		b.cancelFn = nil
	}
	b.mx.Unlock()
	b.stopLiveFilter()
	b.GetModel().RemoveListener(b)
	b.CmdBuff().RemoveListener(b)
	b.Table.Stop()
}

func (b *Browser) SetFilter(s string, wipe bool) {
	b.CmdBuff().SetText(s, "", wipe)
}

func (b *Browser) SetLabelSelector(sel labels.Selector, wipe bool) {
	if sel != nil {
		b.CmdBuff().SetText(sel.String(), "", wipe)
	}
	b.GetModel().SetLabelSelector(sel)
}

// BufferChanged indicates the buffer was changed.
// Plain text and fuzzy filters are applied live against the rows already in
// memory. Label selectors change what the model loads, so they still wait for
// the buffer to be accepted.
func (b *Browser) BufferChanged(text, _ string) {
	if internal.IsLabelSelector(text) {
		return
	}

	b.filterMx.Lock()
	defer b.filterMx.Unlock()
	if b.filterTimer != nil {
		b.filterTimer.Stop()
	}
	b.filterTimer = time.AfterFunc(liveFilterDelay, func() {
		b.renderFiltered(false)
	})
}

func (b *Browser) stopLiveFilter() {
	b.filterMx.Lock()
	defer b.filterMx.Unlock()
	if b.filterTimer != nil {
		b.filterTimer.Stop()
		b.filterTimer = nil
	}
}

// renderFiltered re-applies the current filter to the model's cached rows and
// redraws the table, without going back to the informer cache or the API.
func (b *Browser) renderFiltered(pushHistory bool) {
	mdata := b.GetModel().Peek()
	if mdata.HeaderCount() == 0 {
		return // nothing loaded yet; the first model update will render
	}
	cdata := b.Update(mdata, b.App().Conn().HasMetrics())
	b.app.QueueUpdateDraw(func() {
		if b.getUpdating() {
			return
		}
		b.setUpdating(true)
		defer b.setUpdating(false)
		b.UpdateUI(cdata, mdata)
		if pushHistory && b.GetRowCount() > 1 {
			b.App().filterHistory.Push(b.CmdBuff().GetText())
		}
	})
}

func labelsString(sel labels.Selector) string {
	if sel == nil {
		return ""
	}
	return sel.String()
}

// BufferCompleted indicates input was accepted.
func (b *Browser) BufferCompleted(text, _ string) {
	if internal.IsLabelSelector(text) {
		if sel, err := ui.ExtractLabelSelector(text); err == nil {
			b.GetModel().SetLabelSelector(sel)
		}
	} else {
		b.GetModel().SetLabelSelector(labels.Everything())
	}
}

// BufferActive indicates the buff activity changed.
func (b *Browser) BufferActive(state bool, _ model.BufferKind) {
	if state {
		return
	}
	b.stopLiveFilter()

	// Only reload the model when the label selector changed; text filters
	// are applied client-side to the rows already in memory.
	if sel := labelsString(b.GetModel().GetLabelSelector()); sel != b.loadedLabels {
		if err := b.GetModel().Refresh(b.GetContext()); err != nil {
			slog.Error("Model refresh failed",
				slogs.GVR, b.GVR(),
				slogs.Error, err,
			)
		}
		b.loadedLabels = sel
	}
	b.renderFiltered(true)
}

func (b *Browser) prepareContext() context.Context {
	ctx := b.defaultContext()

	b.mx.Lock()
	if b.cancelFn != nil {
		b.cancelFn()
	}
	ctx, b.cancelFn = context.WithCancel(ctx)
	b.mx.Unlock()

	if b.contextFn != nil {
		ctx = b.contextFn(ctx)
	}
	if path, ok := ctx.Value(internal.KeyPath).(string); ok && path != "" {
		b.Path = path
	}
	b.mx.Lock()
	b.SetContext(ctx)
	b.mx.Unlock()

	return ctx
}

func (b *Browser) refresh() {
	b.Start()
}

// Name returns the component name.
func (b *Browser) Name() string { return b.meta.Kind }

// SetContextFn populates a custom context.
func (b *Browser) SetContextFn(f ContextFunc) { b.contextFn = f }

// GetContextFn returns the current context function.
func (b *Browser) GetContextFn() ContextFunc { return b.contextFn }

// GetTable returns the underlying table.
func (b *Browser) GetTable() *Table { return b.Table }

// Aliases returns all available aliases.
func (b *Browser) Aliases() sets.Set[string] {
	return aliases(b.meta, b.app.command.AliasesFor(client.NewGVRFromMeta(b.meta)))
}

// ----------------------------------------------------------------------------
// Model Protocol...

// TableNoData notifies view no data is available.
func (b *Browser) TableNoData(mdata *model1.TableData) {
	var cancel context.CancelFunc
	b.mx.RLock()
	cancel = b.cancelFn
	b.mx.RUnlock()

	if !b.app.ConOK() || cancel == nil || !b.app.IsRunning() {
		return
	}
	// Skip warning on first view (likely during initialization)
	if b.firstView.Load() == 0 || mdata.HeaderCount() == 0 {
		b.firstView.Add(1)
		return
	}

	// While the informer cache hasn't synced yet, show a neutral status
	// instead of a misleading "no resources found" warning.
	if synced, err := b.app.factory.HasSynced(b.GVR(), b.GetNamespace()); !synced {
		b.app.QueueUpdateDraw(func() {
			if err != nil {
				b.app.Flash().Warnf("Unable to sync %s: %s", b.GVR(), err)
				return
			}
			b.app.Flash().Infof("Synchronizing %s in %q namespace...", b.GVR(), client.PrintNamespace(b.GetNamespace()))
		})
		return
	}

	cdata := b.Update(mdata, b.app.Conn().HasMetrics())
	b.app.QueueUpdateDraw(func() {
		if b.getUpdating() {
			return
		}
		b.setUpdating(true)
		defer b.setUpdating(false)
		if b.GetColumnCount() == 0 {
			b.app.Flash().Warnf("No resources found for %s in %q namespace", b.GVR(), client.PrintNamespace(b.GetNamespace()))
		}
		b.refreshActions()
		b.UpdateUI(cdata, mdata)
	})
}

// TableDataChanged notifies view new data is available.
func (b *Browser) TableDataChanged(mdata *model1.TableData) {
	var cancel context.CancelFunc
	b.mx.RLock()
	cancel = b.cancelFn
	b.mx.RUnlock()

	if cancel == nil || !b.app.IsRunning() {
		return
	}

	cdata := b.Update(mdata, b.app.Conn().HasMetrics())
	b.app.QueueUpdateDraw(func() {
		if b.getUpdating() {
			return
		}
		b.setUpdating(true)
		defer b.setUpdating(false)
		if b.GetColumnCount() == 0 {
			if client.IsClusterScoped(b.GetNamespace()) {
				b.app.Flash().Infof("Viewing %s...", b.GVR())
			} else {
				b.app.Flash().Infof("Viewing %s in namespace %s", b.GVR(), client.PrintNamespace(b.GetNamespace()))
			}
		}
		b.refreshActions()
		b.UpdateUI(cdata, mdata)
	})
}

// TableLoadFailed notifies view something went south.
func (b *Browser) TableLoadFailed(err error) {
	b.app.QueueUpdateDraw(func() {
		b.app.Flash().Err(err)
		b.App().ClearStatus(false)
	})
}

// ----------------------------------------------------------------------------
// Actions...

func (b *Browser) nsWarpCmd(*tcell.EventKey) *tcell.EventKey {
	path := b.GetTable().GetSelectedItem()
	if path == "" {
		return nil
	}

	o, err := b.app.factory.Get(b.GVR(), path, true, nil)
	if err != nil {
		return nil
	}
	u, ok := o.(*unstructured.Unstructured)
	if !ok {
		return nil
	}
	b.App().gotoResource(b.GVR().String()+" "+u.GetNamespace(), "", true, true)

	return nil
}

func (b *Browser) viewCmd(evt *tcell.EventKey) *tcell.EventKey {
	path := b.GetSelectedItem()
	if path == "" {
		return evt
	}

	v := NewLiveView(b.app, yamlAction, model.NewYAML(b.GVR(), path))
	if err := v.app.inject(v, false); err != nil {
		v.app.Flash().Err(err)
	}

	return nil
}

func (b *Browser) helpCmd(evt *tcell.EventKey) *tcell.EventKey {
	if b.CmdBuff().InCmdMode() {
		return nil
	}

	return evt
}

func (b *Browser) resetCmd(evt *tcell.EventKey) *tcell.EventKey {
	if !b.CmdBuff().InCmdMode() {
		hasFilter := !b.CmdBuff().Empty()
		b.CmdBuff().ClearText(false)
		if hasFilter {
			b.GetModel().SetLabelSelector(labels.Everything())
			b.Refresh()
		}
		return b.App().PrevCmd(evt)
	}

	b.CmdBuff().Reset()
	if internal.IsLabelSelector(b.CmdBuff().GetText()) {
		b.Start()
	}
	b.Refresh()

	return nil
}

func (b *Browser) filterCmd(evt *tcell.EventKey) *tcell.EventKey {
	if !b.CmdBuff().IsActive() {
		return evt
	}

	b.CmdBuff().SetActive(false)
	if internal.IsLabelSelector(b.CmdBuff().GetText()) {
		b.Start()
		return nil
	}
	b.Refresh()

	return nil
}

func (b *Browser) enterCmd(evt *tcell.EventKey) *tcell.EventKey {
	path := b.GetSelectedItem()
	if b.filterCmd(evt) == nil || path == "" {
		return nil
	}

	// Check for custom jump rules first
	if rule, ok := b.App().CustomJumps().GetRule(b.GVR()); ok {
		if err := customJump(b.app, b.GVR(), path, rule); err != nil {
			b.app.Flash().Errf("Custom jump failed: %s", err)
		}
		return nil
	}

	// Fall back to default behavior
	f := describeResource
	if b.enterFn != nil {
		f = b.enterFn
	}
	f(b.app, b.GetModel(), b.GVR(), path)

	return nil
}

func (b *Browser) refreshCmd(*tcell.EventKey) *tcell.EventKey {
	b.app.Flash().Info("Refreshing...")
	b.refresh()

	return nil
}

func (b *Browser) deleteCmd(evt *tcell.EventKey) *tcell.EventKey {
	selections := b.GetSelectedItems()
	if len(selections) == 0 {
		return evt
	}

	b.Stop()
	defer b.Start()
	{
		msg := fmt.Sprintf("Delete %s %s?", b.GVR().R(), selections[0])
		if len(selections) > 1 {
			msg = fmt.Sprintf("Delete %d marked %s?", len(selections), b.GVR())
			if hidden := b.countHiddenMarks(selections); hidden > 0 {
				msg += fmt.Sprintf(" (%d currently hidden by filter)", hidden)
			}
		}
		if !dao.IsK8sMeta(b.meta) {
			b.simpleDelete(selections, msg)
			return nil
		}
		b.resourceDelete(selections, msg)
	}

	return nil
}

// countHiddenMarks returns the number of marked items not visible in the current filtered view.
func (b *Browser) countHiddenMarks(selections []string) int {
	if b.CmdBuff().Empty() {
		return 0
	}
	filtered := b.GetTable().GetFilteredData()
	var hidden int
	for _, sel := range selections {
		if _, ok := filtered.FindRow(sel); !ok {
			hidden++
		}
	}
	return hidden
}

func (b *Browser) describeCmd(evt *tcell.EventKey) *tcell.EventKey {
	path := b.GetSelectedItem()
	if path == "" {
		return evt
	}
	describeResource(b.app, b.GetModel(), b.GVR(), path)

	return nil
}

func (b *Browser) editCmd(evt *tcell.EventKey) *tcell.EventKey {
	path := b.GetSelectedItem()
	if path == "" {
		return evt
	}

	b.Stop()
	defer b.Start()
	if err := editRes(b.app, b.GVR(), path); err != nil {
		b.App().Flash().Err(err)
	}

	return nil
}

func editRes(app *App, gvr *client.GVR, path string) error {
	if path == "" {
		return fmt.Errorf("nothing selected %q", path)
	}
	ns, n := client.Namespaced(path)
	if n == "" {
		return fmt.Errorf("missing resource name in path %q", path)
	}
	if client.IsClusterScoped(ns) {
		ns = client.BlankNamespace
	}
	if ok, err := app.Conn().CanI(ns, gvr, n, client.PatchAccess); !ok || err != nil {
		return fmt.Errorf("current user can't edit resource %s", gvr)
	}

	args := make([]string, 0, 10)
	args = append(args, "edit", gvr.FQN(n))
	if ns != client.BlankNamespace {
		args = append(args, "-n", ns)
	}
	if err := runK(app, &shellOpts{clear: true, args: args}); err != nil {
		app.Flash().Errf("Edit command failed: %s", err)
	}

	return nil
}

func (b *Browser) switchNamespaceCmd(evt *tcell.EventKey) *tcell.EventKey {
	i, err := strconv.Atoi(string(evt.Rune()))
	if err != nil {
		slog.Error("Unable to convert keystroke", slogs.Error, err)
		return nil
	}
	ns := b.namespaces[i]

	auth, err := b.App().factory.Client().CanI(ns, b.GVR(), "", client.ListAccess)
	if !auth {
		if err == nil {
			err = fmt.Errorf("access denied for user on: %s/%s", ns, b.GVR())
		}
		b.App().Flash().Err(err)
		return nil
	}

	if err := b.app.switchNS(ns); err != nil {
		b.App().Flash().Err(err)
		return nil
	}
	b.setNamespace(ns)
	if client.IsClusterScoped(ns) {
		b.app.Flash().Infof("Viewing %s...", b.GVR())
	} else {
		b.app.Flash().Infof("Viewing %s in namespace `%s`...", b.GVR(), client.PrintNamespace(ns))
	}
	b.refresh()
	b.UpdateTitle()
	b.SelectRow(1, 0, true)
	b.app.CmdBuff().Reset()
	if err := b.app.Config.SetActiveNamespace(b.GetModel().GetNamespace()); err != nil {
		slog.Error("Unable to set active namespace during ns switch", slogs.Error, err)
	}

	return nil
}

// ----------------------------------------------------------------------------
// Helpers...

func (b *Browser) setNamespace(ns string) {
	ns = client.CleanseNamespace(ns)
	if b.GetModel().InNamespace(ns) {
		return
	}
	if !b.meta.Namespaced {
		ns = client.ClusterScope
	}
	b.GetModel().SetNamespace(ns)
	b.GetTable().ClearMarks()
}

func (b *Browser) defaultContext() context.Context {
	ctx := context.WithValue(context.Background(), internal.KeyFactory, b.app.factory)
	ctx = context.WithValue(ctx, internal.KeyGVR, b.GVR())
	ctx = context.WithValue(ctx, internal.KeyPath, b.Path)
	if internal.IsLabelSelector(b.CmdBuff().GetText()) {
		if sel, err := ui.ExtractLabelSelector(b.CmdBuff().GetText()); err == nil {
			ctx = context.WithValue(ctx, internal.KeyLabels, sel)
		}
	}
	ctx = context.WithValue(ctx, internal.KeyNamespace, client.CleanseNamespace(b.App().Config.ActiveNamespace()))
	ctx = context.WithValue(ctx, internal.KeyWithMetrics, b.app.factory.Client().HasMetrics())

	return ctx
}

func (b *Browser) refreshActions() {
	if top := b.App().Content.Top(); top != nil && top.Name() != b.Name() {
		return
	}
	aa := ui.NewKeyActionsFromMap(ui.KeyMap{
		ui.KeyC:        ui.NewKeyAction("Copy", b.cpCmd, false),
		tcell.KeyEnter: ui.NewKeyAction("View", b.enterCmd, false),
		tcell.KeyCtrlR: ui.NewKeyAction("Refresh", b.refreshCmd, false),
	})

	if b.app.ConOK() {
		b.namespaceActions(aa)
		if !b.app.Config.IsReadOnly() {
			if client.Can(b.meta.Verbs, "edit") {
				aa.Add(ui.KeyE, ui.NewKeyActionWithOpts("Edit", b.editCmd,
					ui.ActionOpts{
						Visible:   true,
						Dangerous: true,
					}))
			}
			if client.Can(b.meta.Verbs, "delete") {
				aa.Add(tcell.KeyCtrlD, ui.NewKeyActionWithOpts("Delete", b.deleteCmd,
					ui.ActionOpts{
						Visible:   true,
						Dangerous: true,
					}))
			}
		} else {
			b.Actions().ClearDanger()
		}
	}
	if !dao.IsK9sMeta(b.meta) {
		aa.Add(ui.KeyY, ui.NewKeyAction(yamlAction, b.viewCmd, true))
		aa.Add(ui.KeyD, ui.NewKeyAction("Describe", b.describeCmd, true))
	}
	for _, f := range b.bindKeysFn {
		f(aa)
	}
	b.Actions().Merge(aa)

	if !b.actionsLoaded.Load() {
		// pluginActions no-ops without a live connection: don't cache until one actually loads.
		connOK := b.app.Conn() != nil && b.app.Conn().ConnectionOK()
		if err := pluginActions(b, b.Actions()); err != nil {
			slog.Warn("Plugins load failed", slogs.Error, err)
			b.app.Logo().Warn("Plugins load failed!")
		}
		if err := hotKeyActions(b, b.Actions()); err != nil {
			slog.Warn("Hotkeys load failed", slogs.Error, err)
			b.app.Logo().Warn("HotKeys load failed!")
		}
		if connOK {
			b.actionsLoaded.Store(true)
		}
	}
	b.app.Menu().HydrateMenu(b.Hints())
}

func (b *Browser) namespaceActions(aa *ui.KeyActions) {
	if !b.meta.Namespaced || b.GetTable().Path != "" {
		return
	}
	aa.Add(ui.KeyN, ui.NewKeyAction("Copy Namespace", b.cpNsCmd, false))
	if b.meta.Namespaced {
		aa.Add(ui.KeyW, ui.NewKeyAction("Warp To Namespace", b.nsWarpCmd, true))
	}

	b.namespaces = make(map[int]string, data.MaxFavoritesNS)
	var index int
	if ok, _ := b.app.Conn().CanI(client.NamespaceAll, client.NsGVR, "", client.ListAccess); ok {
		aa.Add(ui.Key0, ui.NewKeyAction(client.NamespaceAll, b.switchNamespaceCmd, true))
		b.namespaces[0] = client.NamespaceAll
		index = 1
	}
	favNamespaces := b.app.Config.FavNamespaces()
	for _, ns := range favNamespaces {
		if ns == client.NamespaceAll {
			continue
		}
		if numKey, ok := ui.NumKeys[index]; ok {
			aa.Add(numKey, ui.NewKeyAction(ns, b.switchNamespaceCmd, true))
			b.namespaces[index] = ns
			index++
		} else {
			slog.Warn("No number key available for favorite namespace. Skipping...",
				slogs.Namespace, ns,
				slogs.Index, index,
				slogs.Max, len(favNamespaces),
			)
			break
		}
	}
}

func (b *Browser) simpleDelete(selections []string, msg string) {
	d := b.app.Styles.Dialog()
	dialog.ShowConfirm(&d, b.app.Content.Pages, "Confirm Delete", msg, func() {
		b.ShowDeleted()
		if len(selections) > 1 {
			b.app.Flash().Infof("Delete %d marked %s", len(selections), b.GVR().R())
		} else {
			b.app.Flash().Infof("Delete resource %s %s", b.GVR(), selections[0])
		}
		for _, sel := range selections {
			nuker, ok := b.accessor.(dao.Nuker)
			if !ok {
				b.app.Flash().Errf("Invalid nuker %T", b.accessor)
				continue
			}
			if err := nuker.Delete(context.Background(), sel, nil, dao.DefaultGrace); err != nil {
				b.app.Flash().Errf("Delete failed with `%s", err)
			} else {
				b.app.factory.DeleteForwarder(sel)
			}
			b.GetTable().DeleteMark(sel)
		}
		b.refresh()
	}, func() {})
}

func (b *Browser) resourceDelete(selections []string, msg string) {
	okFn := func(propagation *metav1.DeletionPropagation, force bool) {
		b.ShowDeleted()
		if len(selections) > 1 {
			b.app.Flash().Infof("Delete %d marked %s", len(selections), b.GVR())
		} else {
			b.app.Flash().Infof("Delete resource %s %s", b.GVR(), selections[0])
		}
		for _, sel := range selections {
			grace := dao.DefaultGrace
			if force {
				grace = dao.ForceGrace
			}
			if err := b.GetModel().Delete(b.defaultContext(), sel, propagation, grace); err != nil {
				b.app.Flash().Errf("Delete failed with `%s", err)
			} else {
				b.app.factory.DeleteForwarder(sel)
			}
			b.GetTable().DeleteMark(sel)
		}
		b.refresh()
	}
	d := b.app.Styles.Dialog()
	dialog.ShowDelete(&d, b.app.Content.Pages, msg, okFn, func() {})
}
