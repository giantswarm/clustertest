# vcluster on grizzly: spike test plan (TASKS-02)

Throwaway manifests for the TASKS-02 spike. Test org: `vcspike`, namespace `org-vcspike`, vcluster `vcspike`.

| File | What |
|---|---|
| `organization.yaml` | Test Org, labelled `giantswarm.io/e2e-vcluster` |
| `kustomization.yaml` | ResourceQuota, HelmRepository (`charts.loft.sh`), vcluster HelmRelease, values ConfigMap from `values.yaml` |
| `values.yaml` | Hardened vcluster 0.37.2 values |
| `sample-app/` | hello-world 3.2.3 HelmRelease deployed into the vcluster through `vc-vcspike` (key `config`) |

Offline checks already done: `helm template` plus `kyverno apply` with grizzly's own ClusterPolicies (PSS set, registries, emptyDir, `flux-multi-tenancy`). No Enforce failures. Remaining Audit warning: images from `ghcr.io` (`restrict-image-registries` is Audit on grizzly).

All `kubectl` commands below use a temporary kubeconfig from `tsh kube login grizzly` (`KUBECONFIG=<tmp>`), never the default one.

## 1. Create the org

```sh
kubectl apply -f organization.yaml
kubectl wait --for=jsonpath='{.status.namespace}'=org-vcspike organization/vcspike --timeout=2m
kubectl -n org-vcspike get sa automation
```

## 2. Pre-flight on the org namespace

```sh
kubectl -n org-vcspike get networkpolicy,ciliumnetworkpolicy,resourcequota,limitrange
kubectl get ciliumclusterwidenetworkpolicy
kubectl get mutatingwebhookconfiguration,validatingwebhookconfiguration -o name
```

Record anything that selects `org-*` namespaces.

## 3. Install the vcluster and time it

```sh
date -u +%FT%TZ                      # T0
kubectl apply -k .
kubectl -n org-vcspike wait helmrelease/vcspike --for=condition=Ready --timeout=10m
date -u +%FT%TZ                      # T1: HelmRelease Ready
kubectl -n org-vcspike get pods -w   # until coredns-*-x-kube-system-x-vcspike is Running, then T2
```

Also check `/readyz` through the vcluster kubeconfig (step 5). Time to ready = T2 - T0. Repeat 3 times (teardown in between) and record each.

If a pod is rejected or crashloops:
- `kubectl -n org-vcspike get events --sort-by=.lastTimestamp`
- `kubectl get policyreport -n org-vcspike -o wide`
- `kubectl -n org-vcspike logs deploy/vcspike -c syncer`. Look for permission errors on write paths (non-root) and on cluster-scoped resources (no ClusterRole, see Progress in TASKS-02).

## 4. Policy reports

```sh
kubectl get policyreport -n org-vcspike -o json | jq '.items[].results[] | select(.result!="pass") | {policy, rule, resources}'
```

Expect only `restrict-image-registries` (Audit). Check that the synced CoreDNS pod passes everything.

## 5. Sample app through Flux

```sh
kubectl apply -k sample-app
kubectl -n org-vcspike wait helmrelease/vcspike-hello-world --for=condition=Ready --timeout=5m
kubectl -n org-vcspike get secret vc-vcspike -o jsonpath='{.data.config}' | base64 -d > <tmp>/vc.kubeconfig
kubectl -n org-vcspike port-forward svc/vcspike 18443:443 &
kubectl --kubeconfig <tmp>/vc.kubeconfig --server https://localhost:18443 get --raw /readyz
kubectl --kubeconfig <tmp>/vc.kubeconfig --server https://localhost:18443 -n hello-world get deploy,pods,svc
kubectl --kubeconfig <tmp>/vc.kubeconfig --server https://localhost:18443 -n hello-world run probe --rm -i --restart=Never \
  --image=gsoci.azurecr.io/giantswarm/nginx-unprivileged:1.31-alpine --overrides='{"spec":{"securityContext":{"runAsNonRoot":true,"runAsUser":101,"seccompProfile":{"type":"RuntimeDefault"}},"containers":[{"name":"probe","image":"gsoci.azurecr.io/giantswarm/nginx-unprivileged:1.31-alpine","command":["wget","-qO-","http://hello-world.hello-world.svc"],"resources":{"requests":{"cpu":"10m","memory":"16Mi"}},"securityContext":{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]}}}]}}'
```

Pods created inside the vcluster are synced to grizzly and go through its Enforce PSS rules, so the probe needs a restricted security context. The ResourceQuota counts requests, so it also needs CPU and memory requests. Also run it once without `--overrides` and record how the rejection shows up inside the vcluster (test authors will hit this).

Confirms Flux reaches `https://vcspike.org-vcspike.svc:443`, the cert covers `localhost`, and synced pods pass Kyverno on grizzly.

## 6. Port-forward from cicdprod (needs approval, creates a pod on cicdprod)

Temporary pod in `tekton-pipelines` on cicdprod, with `cluster-test-suites-mc-kubeconfig` mounted, using its `capa` context:

1. Read the vcluster kubeconfig at runtime through the `capa` context (no extra secret on cicdprod).
2. `kubectl --context capa -n org-vcspike port-forward svc/vcspike 18443:443`, wrapped in a loop that logs each exit with a timestamp and restarts.
3. A second loop runs `kubectl get --raw /readyz` and `get pods -A` against `https://localhost:18443` every 5s for 35 minutes, logging failures with timestamps.
4. From the logs: number of drops, reconnect time (exit to first successful request), total failed requests.

Reliable means no failed requests besides a reconnect of a few seconds at most. Otherwise fall back to exposing the vcluster on grizzly, and ask before doing so.

## 7. Teardown

```sh
kubectl delete -k sample-app
kubectl -n org-vcspike delete helmrelease vcspike --wait
kubectl delete organization vcspike
kubectl get clusterrole,clusterrolebinding -l release=vcspike   # expect none
```

Delete the cicdprod test pod.
