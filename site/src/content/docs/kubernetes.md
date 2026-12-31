---
title: Kubernetes
description: Run the daemon on GKE with Workload Identity.
---

The repository has manifests for one replica of the daemon on a
[GKE](https://docs.cloud.google.com/kubernetes-engine/docs) cluster with
[Workload Identity](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/workload-identity).
The image runs on amd64 and arm64 nodes.

## Service account

```sh
export PROJECT_ID=my-project
export SA=cloudsql-autoscaler@$PROJECT_ID.iam.gserviceaccount.com

gcloud iam service-accounts create cloudsql-autoscaler --project "$PROJECT_ID"

for role in roles/monitoring.viewer roles/cloudsql.viewer; do
  gcloud projects add-iam-policy-binding "$PROJECT_ID" \
    --member "serviceAccount:$SA" --role "$role"
done

gcloud iam service-accounts add-iam-policy-binding "$SA" --project "$PROJECT_ID" \
  --role roles/iam.workloadIdentityUser \
  --member "serviceAccount:$PROJECT_ID.svc.id.goog[cloudsql-autoscaler/cloudsql-autoscaler]"
```

The viewer role is enough for a dry run. To let it make changes, grant `roles/cloudsql.editor`.

## Deploy

The ConfigMap in the repository runs the daemon in dry run: it logs what it would change and
changes nothing.

```sh
git clone https://github.com/fraser-isbester/cloudsql-autoscaler.git
cd cloudsql-autoscaler/deploy/kubernetes

sed -i.bak "s/@PROJECT_ID\./@$PROJECT_ID./" rbac.yaml

for f in namespace rbac configmap deployment service; do
  kubectl apply -f "$f.yaml"
done
```

`service.yaml` also has a `ServiceMonitor` for the Prometheus Operator. Without the operator,
`kubectl` reports an error for that object only, and the rest works. The pods also carry the usual
`prometheus.io` scrape annotations.

## Logs

```sh
kubectl logs -n cloudsql-autoscaler deployment/cloudsql-autoscaler -f
```

The first check starts right away.

## Status

To confirm the project, the interval and whether it is a dry run, ask the daemon:

```sh
kubectl port-forward -n cloudsql-autoscaler deployment/cloudsql-autoscaler 8080
```

Then, in another terminal:

```sh
curl localhost:8080/status
```

The other [endpoints](/labs/cloudsql-autoscaler/daemon/#endpoints) answer on the same port.

## Turn off dry run

Read the recommendations in the logs first, and read about
[repeated changes](/labs/cloudsql-autoscaler/scaling/#repeated-changes). When you want the daemon
to make changes, grant `roles/cloudsql.editor` (see above), then set dry run off and restart the pod:

```sh
sed -i.bak 's/dry-run: "true"/dry-run: "false"/' configmap.yaml
kubectl apply -f configmap.yaml
kubectl rollout restart -n cloudsql-autoscaler deployment/cloudsql-autoscaler
```

## Settings

Edit `configmap.yaml`, apply it, and restart the pod to pick it up:

```sh
kubectl apply -f configmap.yaml
kubectl rollout restart -n cloudsql-autoscaler deployment/cloudsql-autoscaler
```

| Key | Default in the manifest | Flag |
| --- | --- | --- |
| `profile` | `default` | `--profile` |
| `interval` | `30m` | `--interval` |
| `dry-run` | `true` | `--dry-run` |
| `http-port` | `8080` | `--http-port` |
| `metrics` | `true` | `--metrics` |

Any other flag, such as `--force`, goes in the `args` of `deployment.yaml`. If you change the port,
change `containerPort` there too.

## Use another project

The daemon looks at the project that the cluster is in. For a different one, name it on the pod, and
grant the roles above there:

```sh
kubectl patch deployment cloudsql-autoscaler -n cloudsql-autoscaler --type merge -p \
  '{"spec":{"template":{"metadata":{"annotations":{"gcp-project-id":"other-project"}}}}}'
```

One daemon covers one project.

## Uninstall

```sh
kubectl delete namespace cloudsql-autoscaler
kubectl delete clusterrole,clusterrolebinding cloudsql-autoscaler
```
