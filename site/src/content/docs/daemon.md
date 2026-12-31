---
title: Daemon mode
description: Running on an interval, the container image, endpoints and metrics.
---

```sh
cloudsql-autoscaler --daemon --project my-project --interval 1h
```

It checks once at the start and then at every interval, 30 minutes by default. It is a dry run like
any other until you add `--dry-run=false`, and logs how many instances it would change. If a check
fails, it logs the error and tries again at the next one.

:::caution[Keep the daemon in dry run for now]
With `--dry-run=false`, the daemon can move an instance several sizes in a row, because it does not
wait for [new measurements after a change](/labs/cloudsql-autoscaler/scaling/#repeated-changes).
On Enterprise Plus nothing stops it from moving up every 30 minutes, or down every 3 hours, until
the old measurements have aged out. Use the daemon to watch, and apply changes with single runs.
:::

The daemon always looks at every instance in the project. `--instance` and `--output` have no effect
on it.

## Container image

Images for `linux/amd64` and `linux/arm64` are on the GitHub Container Registry:

```sh
docker run --rm -p 127.0.0.1:8080:8080 --user "$(id -u)" \
  -v "$HOME/.config/gcloud/application_default_credentials.json:/adc.json:ro" \
  -e GOOGLE_APPLICATION_CREDENTIALS=/adc.json \
  ghcr.io/fraser-isbester/cloudsql-autoscaler:latest \
  --daemon --project my-project
```

`--user` lets the process read your credentials file; without it, it runs as user 65532. To stay
on one build, use the digest that `docker pull` prints: `cloudsql-autoscaler@sha256:…`.

On Google Cloud, attach a service account instead of mounting a file. For a cluster, see
[Kubernetes](/labs/cloudsql-autoscaler/kubernetes/).

## Endpoints

On port 8080, or the one set with `--http-port`:

| Path | Answers |
| --- | --- |
| `/health`, `/healthz` | 200 while the process is up |
| `/ready`, `/readyz` | 200 once the daemon has started |
| `/status` | the project, interval, port and whether it is a dry run, as JSON |
| `/metrics` | Prometheus metrics, unless `--metrics=false` |

None of them checks that Google Cloud can be reached. To notice failing checks, alert on
`cloudsql_autoscaler_errors_total`, and on `cloudsql_autoscaler_instances_analyzed` falling below
`cloudsql_autoscaler_instances_total`. An instance that cannot be read is only logged and left out, so
it does not count as an error. There is no authentication, so do not expose the port.
[Alerts](/labs/cloudsql-autoscaler/alerts/) has Prometheus rules for these.

## Metrics

Every name starts with `cloudsql_autoscaler_`.

<!-- generated: metrics -->

| Metric | Type | Meaning |
| --- | --- | --- |
| `cycle_duration_seconds` | gauge | Duration of the last autoscaling cycle in seconds |
| `cycles_total` | counter | Total number of autoscaling cycles completed |
| `errors_total{error_type}` | counter | Total number of autoscaling errors by type |
| `instances_analyzed` | gauge | Number of instances successfully analyzed |
| `instances_scalable` | gauge | Number of instances that need scaling |
| `instances_total` | gauge | Total number of Cloud SQL instances in the project |
| `scaling_operations_total{instance, result}` | counter | Total number of scaling operations by instance and result |

<!-- end generated -->

`error_type` is `analysis_error` when the project could not be read, `scaling_failed` when a change
was refused or failed, and `panic` for a bug. `result` is `success` or `failed`. A labelled metric
appears once it has something to count.
