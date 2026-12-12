# K9s community plugins

K9s plugins extend the tool to provide additional functionality via actions to further help you observe or administer
your Kubernetes clusters.

Following is an example of some plugin files in this directory. Other files are not listed in this table.

| Plugin-Name                    | Description                                                                               | Available on Views                  | Shortcut    | Kubectl plugin, external dependencies                                                 |
|--------------------------------|-------------------------------------------------------------------------------------------|-------------------------------------|-------------|---------------------------------------------------------------------------------------|
| ai-incident-investigation.yaml | Run AI investigation on application issues to find the root cause in seconds              | all                                 | Shift-h/o   | [HolmesGPT](https://github.com/robusta-dev/holmesgpt)                                 |
| argocd.yaml                    | Inspect and operate ArgoCD Applications: drift, conditions, history, refresh, sync, auto-sync | applications                        | Shift-D/G/H/R/Y/Z/J/B | [jq](https://stedolan.github.io/jq/), [kubectl](https://kubernetes.io/docs/tasks/tools/) |
| argo-workflows.yaml            | View, watch, terminate and trigger argo workflows                                         | workflows/workflowtemplates/cronworkflows | v/Shift-w/t/s | [Argo Workflows](https://argo-workflows.readthedocs.io/en/latest/)            |
| behold.yaml                    | Draw the selected object and what it references with behold, in a browser                 | deployments/statefulsets/daemonsets/replicasets/services/pods/jobs/cronjobs/ingresses | Shift-B     | [kubectl-behold](https://github.com/INTENTIUS/behold/tree/main/surfaces/kubectl-behold), Node 20 |
| cloudnative-pg.yaml                | Manage CloudNative-PG Cluster CR(D)s                        | cluster                        | b/h/l/p/r/s/Shift-H/L/R/S     | [kubectl-cnpg](https://cloudnative-pg.io/docs/current/kubectl-plugin/)                                   |
| crd-wizard.yaml                | Clear and intuitive interface for visualizing and exploring CR(D)s                        | applications                        | Shift-w     | [crd-wizard](https://github.com/pehlicd/crd-wizard)                                   |
| debug-container.yaml           | Add [ephemeral debug container](1)<br>([nicolaka/netshoot](2))                            | containers                          | Shift-d     |                                                                                       |
| dive.yaml                      | Dive image layers                                                                         | containers                          | d           | [Dive](https://github.com/wagoodman/dive)                                             |
| dup.yaml                       | Duplicate, edit and Debug resources                                                       | all                                 | Shift-d/e/v | [dup](https://github.com/vash/dup)                                                    |
| external-secrets.yaml          | Refresh external/push-secrets                                                             | externalsecrets/pushsecrets         | Shift-R     | [External Secrets](https://external-secrets.io)                                       |
| get-all-namespace-resources.yaml  | List all namespace resources (using standard kubectl)                                  | all                                 | m           | [kubectl](https://kubernetes.io/docs/tasks/tools/) |
| get-all.yaml                   | get all resources in a namespace                                                          | all                                 | g           | [Krew](https://krew.sigs.k8s.io/), [ketall](https://github.com/corneliusweig/ketall/) |
| helm-diff.yaml                 | Diff with previous revision / current revision                                            | helm/history                        | Shift-D/Q   | [helm-diff](https://github.com/databus23/helm-diff)                                   |
| job-suspend.yaml               | Suspends a running cronjob                                                                | cronjobs                            | Ctrl-s      |                                                                                       |
| k3d-root-shell.yaml            | Root shell to k3d container                                                               | containers                          | Shift-s     | [jq](https://stedolan.github.io/jq/)                                                  |
| karpenter.yaml                 | Navigate between Karpenter NodePools, their Nodes and NodeClaims                          | nodepools/nodes/nodeclaims          | Shift-N/Shift-C/Shift-P/n | [Karpenter](https://karpenter.sh)                                     |
| keda-toggle.yaml               | Enable/disable [keda](3) ScaledObject autoscaler                                          | scaledobjects                       | Ctrl-N      |                                                                                       |
| kube-metrics.yaml              | Visualize live pod/node metric graphs (Memory/CPU)                                        | pods/nodes                          | m           | [kube-metics](https://github.com/bakito/kube-metrics)                                 |
| log-stern.yaml                 | View resource logs using stern                                                            | pods                                | Ctrl-l      |                                                                                       |
| log-jq.yaml                    | View resource logs using jq                                                               | pods                                | Ctrl-j      | kubectl-plugins/kubectl-jq                                                            |
| log-bunyan.yaml                | View pods, service, deployment logs using bunyan                                          | pods, service, deployment           | Ctrl-l      | [Bunyan](https://www.npmjs.com/package/bunyan)                                        |
| log-full.yaml                  | get full logs from pod/container                                                          | pods/containers                     | Ctrl-l      |                                                                                       |
| log-hl.yaml                    | View pod/container logs rendered by hl (JSON and logfmt as readable records)              | pods/containers                     | Shift-L     | [hl](https://github.com/pamburus/hl)                                                  |
| pvc-debug-container.yaml       | Add ephemeral debug container with pvc mounted                                            | pods                                | s           | kubectl                                                                               |
| resource-recommendations.yaml  | View recommendations for CPU/Memory requests based on historical data                     | deployments/daemonsets/statefulsets | Shift-k     | [Robusta KRR](https://github.com/robusta-dev/krr)                                     |
| scale-daemonsets.yaml          | Toggle DaemonSet scale to 0 by adding/removing artificial nodeSelector                     | daemonsets                          | Shift-s     |
| szero.yaml                     | Temporarily scale down/up all deployments, statefulsets, and daemonsets                   | namespaces                          | Shift-d/u   | [szero](https://github.com/jadolg/szero)                                              |
| trace-dns.yaml                 | Trace DNS resolution using Inspektor Gadget (4)                                           | containers/pods/nodes               | Shift-d     |                                                                                       |
| tmux.yaml                      | Split the current tmux pane and open k9s in the new pane                                  | all                                  | Shift-H/V   | [tmux](https://github.com/tmux/tmux)                                                  |
| vector-dev-top.yaml            | Run `vector top` in vector.dev container                                                  | pods/container                      | h           | [vector top](https://vector.dev/highlights/2020-12-23-vector-top/)                    |
| start-alpine.yaml              | Starts a deployment for the `alpine:latest` docker image in the current namespace/context | deployments/pods                    | Ctrl-T      |                                                                                       |
| pvc-resize.yaml                | Resize a PVC using plugin inputs to prompt for the new size                               | pvc                                 | r           |                                                                                       |

[1]: https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/#ephemeral-container

[2]: https://github.com/nicolaka/netshoot

[3]: https://keda.sh/

[4]: https://inspektor-gadget.io/
