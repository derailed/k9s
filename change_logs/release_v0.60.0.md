<img src="https://raw.githubusercontent.com/derailed/k9s/master/assets/k9s.png" align="center" width="800" height="auto"/>

# Release v0.60.0

## Notes

Thank you to all that contributed with flushing out issues and enhancements for K9s!

Heartfelt recognition and major Thank You! to `Ümüt Özalp` for his efforts and care for this project: addressing issues, creating
and managing fixes, triage on slack, ... Be sure to thank him every chance you get!

I'll try to mark some of these issues as fixed. But if you don't mind grab the latest rev
and see if we're happier with some of the fixes!
If you've filed an issue please help me verify and close.

Your support, kindness and awesome suggestions to make K9s better are, as ever, very much noted and appreciated!
Also big thanks to all that have allocated their own time to help others on both slack and on this repo!!

As you may know, K9s is not pimped out by big corporations with deep pockets, thus if you feel K9s is helping in your Kubernetes journey, please consider joining our [sponsorship program](https://github.com/sponsors/derailed) and/or make some noise on social! [@kitesurfer](https://twitter.com/kitesurfer)

On Slack? Please join us [K9slackers](https://join.slack.com/t/k9sers/shared_invite/zt-3360a389v-ElLHrb0Dp1kAXqYUItSAFA)

---

## ♫ Sounds Behind The Release ♭

* [Aprieta - Vincen Garcia](https://www.youtube.com/watch?v=ldQ6hpg9BD0)
* [Riviera Paradise - Stevie Ray Vaughan](https://www.youtube.com/watch?v=3c_8VUL5jks)
* [The Heart That Never Waits - Joe Bonamassa](https://www.youtube.com/watch?v=AnLTOsikbkM)

---

## Help out if you can...

Sponsorships are dropping at an alarming rate which puts this project in the red. This is becoming a concern and sad not to mention unsustainable ;( If you dig `k9s` and want to help the project, please consider `paying it forward!` and don't become just another `satisfied, non paying customer!`. K9s does take a lot of my `free` time to maintain, enhance and keep the light on. Many cool ideas are making it straight to the `freezer` as I just can't budget them in.
I know many of you work for big corporations, so please put in the word/work and have them help us out via sponsorships or other means.

Thank you!

---

## A Word From Our Sponsors...

To all the good folks and orgs below that opted to `pay it forward` and join our sponsorship program, I salute you!!

* [Idrees Faiq](https://github.com/halfriced)
* [topotynn](https://github.com/topotynn)
* [ha17](https://github.com/ha17)
* [Burgy Benjamin](https://github.com/bburgy)
* [gmueller2000privat](https://github.com/gmueller2000privat)
* [Håkon](https://github.com/Hakonslie)
* [Ivan Stana](https://github.com/adonm)
* [Adon Metcalfe](https://github.com/leejones)
* [Steffen Gebert](https://github.com/StephenKing)
* [Alexander Block](https://github.com/codablock)
* [Anthony DeChiaro](https://github.com/taintedkernel)
* [SAP](https://github.com/SAP) ❤️
* [Rob Owens](https://github.com/NachoxMacho)
* [Dalton Hubble](https://github.com/dghubble)
* [Kirill Morozov](https://github.com/kirillmorozov)
* [Bryce F](https://github.com/bryceforsm)
* [Maarten Vanden Branden](https://github.com/firefixmaarten)
* [Edgar Isajanyan](https://github.com/LookBehind)
* [Marcel Bader](https://github.com/Z01d-b3rg)
* [ISM Fantasy Game](https://github.com/ismfg)

> Sponsorship cancellations since the last release: **21!** 🥹

---

## Contributed PRs

Please be sure to give `Big Thanks!` and `ATTA Girls/Boys!` to all the fine contributors for making K9s better for all of us!!

* [#4444](https://github.com/derailed/k9s/pull/4444) fix(skins): validate table, xray, yaml and logs skin sections
* [#4443](https://github.com/derailed/k9s/pull/4443) fix(skins): drop stray colon from addColor in skin schema
* [#4436](https://github.com/derailed/k9s/pull/4436) fix(cmd): reject label selectors with blank key or value
* [#4433](https://github.com/derailed/k9s/pull/4433) docs: remove top-level noIcons from README config example
* [#4434](https://github.com/derailed/k9s/pull/4434) Fix SemVer.IsCurrent comparison of multi-part versions
* [#4426](https://github.com/derailed/k9s/pull/4426) feat(skins): add 911 (992.2) Precision Night Cockpit skin
* [#4403](https://github.com/derailed/k9s/pull/4403) fix: check memory chart lookup in pulse
* [#4391](https://github.com/derailed/k9s/pull/4391) fix(watch): read from api server when informer cache is not synced
* [#4389](https://github.com/derailed/k9s/pull/4389) docs: fix typos in scale-daemonsets plugin comment
* [#4380](https://github.com/derailed/k9s/pull/4380) docs: clarify fuzzy filtering in command mode
* [#4373](https://github.com/derailed/k9s/pull/4373) ci: add manual workflow to retag docker image (#4373)
* [#4371](https://github.com/derailed/k9s/pull/4371) fix(render): only read column attributes after the | separator
* [#4370](https://github.com/derailed/k9s/pull/4370) perf(dao): count node pods once per refresh
* [#4369](https://github.com/derailed/k9s/pull/4369) fix(docker): tag release images with both the version and latest
* [#4360](https://github.com/derailed/k9s/pull/4360) fix(cmd): accept -l label flag in command line
* [#4359](https://github.com/derailed/k9s/pull/4359) fix(custom_jump): Chain context functions instead of overwriting
* [#4358](https://github.com/derailed/k9s/pull/4358) fix(model): keep the case of command and filter history
* [#4356](https://github.com/derailed/k9s/pull/4356) fix(cmd): keep the -f flag when a command line is rebuilt
* [#4355](https://github.com/derailed/k9s/pull/4355) feat: add plugin to scale daemonsets
* [#4346](https://github.com/derailed/k9s/pull/4346) fix(view): keep the dump dir's case when saving a table
* [#4340](https://github.com/derailed/k9s/pull/4340) fix(stale): update stale issue and PR thresholds to 180 days for staleness and 30 days for closure
* [#4334](https://github.com/derailed/k9s/pull/4334) fix(rs,job): flag a ReplicaSet with missing pods and stop flagging finished parallel jobs
* [#4332](https://github.com/derailed/k9s/pull/4332) fix(dp): flag a deployment whose pods were never created
* [#4326](https://github.com/derailed/k9s/pull/4326) fix(client): use the core group for ReplicationControllers so they can be scaled
* [#4323](https://github.com/derailed/k9s/pull/4323) fix(pdb): flag unhealthy PDBs for percent minAvailable and maxUnavailable
* [#4318](https://github.com/derailed/k9s/pull/4318) fix(config): release the aliases lock when an aliases file fails to parse
* [#4313](https://github.com/derailed/k9s/pull/4313) fix(pod): show SchedulingGated for pods held by scheduling gates
* [#4311](https://github.com/derailed/k9s/pull/4311) fix(pod): don't report Init:N/M for a started sidecar that is not ready
* [#4309](https://github.com/derailed/k9s/pull/4309) fix(model1): don't panic sorting a capacity column holding n/a or other text (#4309)
* [#4307](https://github.com/derailed/k9s/pull/4307) feat(pods): show the pinned node for pending DaemonSet pods
* [#4305](https://github.com/derailed/k9s/pull/4305) refactor(Dockerfile): optimize build steps by separating go.mod and source file copies
* [#4300](https://github.com/derailed/k9s/pull/4300) fix(client): report the K9s version in the Kubernetes User-Agent
* [#4296](https://github.com/derailed/k9s/pull/4296) feat(plugins): kcp workspaces
* [#4294](https://github.com/derailed/k9s/pull/4294) fix(view): don't bind CronJob trigger and suspend keys in read-only mode
* [#4284](https://github.com/derailed/k9s/pull/4284) feat(plugins): add log-hl plugin
* [#4276](https://github.com/derailed/k9s/pull/4276) fix: preserve case of label selectors in command prompt
* [#4270](https://github.com/derailed/k9s/pull/4270) fix(tests): improve cancellation handling in log reading tests
* [#4261](https://github.com/derailed/k9s/pull/4261) feat(tmux): add tmux split pane plugins for horizontal and vertical splits
* [#4257](https://github.com/derailed/k9s/pull/4257) fix(ui): guard tree collapse toggle against a nil root
* [#4253](https://github.com/derailed/k9s/pull/4253) fix(model1): batch delete with single reindex
* [#4252](https://github.com/derailed/k9s/pull/4252) fix(browser): load plugins/hotkeys from disk once per view
* [#4251](https://github.com/derailed/k9s/pull/4251) fix(ui): avoid full table rebuild on column navigation
* [#4239](https://github.com/derailed/k9s/pull/4239) fix(plugins): resolve shortcut conflicts with built-in table keys
* [#4233](https://github.com/derailed/k9s/pull/4233) fix(plugins/argocd): Shift-J is Jump Owner, so the whole plugin file fails to load
* [#4229](https://github.com/derailed/k9s/pull/4229) fix(plugins/argocd): target the on-screen cluster and namespace, guard the mutations
* [#4223](https://github.com/derailed/k9s/pull/4223) Add Karpenter plugin (nodepool <-> node/nodeclaim navigation)
* [#4213](https://github.com/derailed/k9s/pull/4213) Add stale workflow exemption labels
* [#4211](https://github.com/derailed/k9s/pull/4211) Make scale replicas field responsive (#4211)
* [#4202](https://github.com/derailed/k9s/pull/4202) docs: clarify custom view GVR keys
* [#4197](https://github.com/derailed/k9s/pull/4197) fix(lint): update golangci-lint version to v2.13
* [#4188](https://github.com/derailed/k9s/pull/4188) test(dao): fix port forwarder test lint issues
* [#4187](https://github.com/derailed/k9s/pull/4187) fix(schema): enhance conditional validation for plugin properties
* [#4183](https://github.com/derailed/k9s/pull/4183) fix(skins): correct Rosé Pine Dawn palette and cover current skin schema
* [#4181](https://github.com/derailed/k9s/pull/4181) fix(render): sort CR Age column by duration regardless of column name casing
* [#4174](https://github.com/derailed/k9s/pull/4174) feat: add flags for flux reconcile helmrelease / kustomization
* [#4172](https://github.com/derailed/k9s/pull/4172) update kubectl in docker to match go package
* [#4168](https://github.com/derailed/k9s/pull/4168) fix: sort wide columns
* [#4164](https://github.com/derailed/k9s/pull/4164) fix: skip namespace validation when -n is explicitly provided
* [#4160](https://github.com/derailed/k9s/pull/4160) fix: don't hang on sync when namespace list is RBAC-denied
* [#4154](https://github.com/derailed/k9s/pull/4154) Always define placeholder and exposed ports in pf
* [#4152](https://github.com/derailed/k9s/pull/4152) docs(readme): remove portForwardAddress from cluster config examples
* [#4151](https://github.com/derailed/k9s/pull/4151) docs: remove nonexistent keepMissingClusters option from config example
* [#4148](https://github.com/derailed/k9s/pull/4148) fix(dao): classify k8s.io resources from CRD discovery
* [#4147](https://github.com/derailed/k9s/pull/4147) fix(dao): allow port-forward with get verb on pods/portforward for K8s 1.31+ WebSocket path
* [#4137](https://github.com/derailed/k9s/pull/4137) fix: apply text filter on top of fault filter
* [#4136](https://github.com/derailed/k9s/pull/4136) fix: sort job duration as time
* [#4128](https://github.com/derailed/k9s/pull/4128) fix(config): plug file descriptor leak in SaveYAML
* [#4125](https://github.com/derailed/k9s/pull/4125) fix: add context flag for kube-metrics plugin
* [#4124](https://github.com/derailed/k9s/pull/4124) fix: restore test workflow push triggers
* [#4118](https://github.com/derailed/k9s/pull/4118) Add cloudnative-pg plugin
* [#4110](https://github.com/derailed/k9s/pull/4110) Add build time flag to override rev check
* [#4104](https://github.com/derailed/k9s/pull/4104) Add Modus theme skins
* [#4094](https://github.com/derailed/k9s/pull/4094) Update crossplane.yaml
* [#4079](https://github.com/derailed/k9s/pull/4079) fix(jumps): implement client-side field selector for persistent volume claims
* [#4070](https://github.com/derailed/k9s/pull/4070) fix(sort): satisfy strict-weak-ordering for duration/capacity columns
* [#4072](https://github.com/derailed/k9s/pull/4072) fix(render): CRD LABELS column always renders empty
* [#4068](https://github.com/derailed/k9s/pull/4068) fix(render): treat out-of-bounds array index in custom columns as missing value
* [#4066](https://github.com/derailed/k9s/pull/4066) ix(customJump): enhance viewer handling to preserve built-in enter-chains
* [#4065](https://github.com/derailed/k9s/pull/4065) fix(env): improve boolean coercion for environment variables to avoid numeric conflicts
* [#4064](https://github.com/derailed/k9s/pull/4064) docs: fix "overriden" typo in README skin config example
* [#4062](https://github.com/derailed/k9s/pull/4062) docs(jumps): clarify field selector key constraints for resource jumps
* [#4056](https://github.com/derailed/k9s/pull/4056) Add configurable context logo
* [#4050](https://github.com/derailed/k9s/pull/4050) fix: update version to v0.51.0 in Makefile
* [#4047](https://github.com/derailed/k9s/pull/4047) fix(exec): use shlex for shell-aware command parsing
* [#4046](https://github.com/derailed/k9s/pull/4046) feat: add ability to toggle fluxinstance reconciliation
* [#4045](https://github.com/derailed/k9s/pull/4045) fix: correct arm64 docker image build
* [#4043](https://github.com/derailed/k9s/pull/4043) fix: make sanitizeEsc non-greedy so multiple tview escapes on one line are all reversed
* [#4041](https://github.com/derailed/k9s/pull/4041) fix(config): add portForwardAddress json tag and shellPod.hostPathVolume schema
* [#4030](https://github.com/derailed/k9s/pull/4030) adding the ClearMarks() after setNamespace()
* [#4012](https://github.com/derailed/k9s/pull/4012) stash timestamp on rows for stable AGE column sorting
* [#3998](https://github.com/derailed/k9s/pull/3998) fix(secret): sort decoded keys
* [#3978](https://github.com/derailed/k9s/pull/3978) fix(dao): increase log channel buffer and add drop counter
* [#3975](https://github.com/derailed/k9s/pull/3975) feat(plugins): add lnav log viewer plugin
* [#3972](https://github.com/derailed/k9s/pull/3972) Make kanagawa dialogs readable
* [#3965](https://github.com/derailed/k9s/pull/3965) fix: warn about hidden marked items in delete confirmation
* [#3951](https://github.com/derailed/k9s/pull/3951) fix: clarify duplicate hotkey error and update flux plugin example

---
<img src="https://raw.githubusercontent.com/derailed/k9s/master/assets/imhotep_logo.png" width="32" height="auto"/> © 2026 Imhotep Software LLC. All materials licensed under [Apache v2.0](http://www.apache.org/licenses/LICENSE-2.0)#