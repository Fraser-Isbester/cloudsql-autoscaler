---
title: Alerts
description: Prometheus rules for watching the daemon.
---

The [daemon](/labs/cloudsql-autoscaler/daemon/) serves Prometheus metrics at `/metrics` on port
8080, unless you pass `--metrics=false`. The [endpoints](/labs/cloudsql-autoscaler/daemon/#endpoints)
have no authentication, so scrape from inside the cluster or network.

## Scraping

The [Kubernetes](/labs/cloudsql-autoscaler/kubernetes/) manifests set it up in two ways:

- `service.yaml` has a `ServiceMonitor` for the Prometheus Operator. It scrapes `/metrics` every 30
  seconds.
- The pods and the Service carry `prometheus.io/scrape`, `prometheus.io/port` and
  `prometheus.io/path` annotations, for a Prometheus that discovers targets by annotation.

Anywhere else, add the host and port as a scrape target.

## Rules

The windows below suit the default `--interval` of 30 minutes.

```yaml
groups:
  - name: cloudsql-autoscaler
    rules:
      - alert: CloudSQLAutoscalerCheckFailed
        expr: |
          increase(cloudsql_autoscaler_errors_total[1h]) > 0
          or (cloudsql_autoscaler_errors_total unless cloudsql_autoscaler_errors_total offset 1h)
        labels:
          severity: warning

      - alert: CloudSQLAutoscalerNotChecking
        expr: |
          (increase(cloudsql_autoscaler_cycles_total[2h]) == 0
            and cloudsql_autoscaler_cycles_total
            and cloudsql_autoscaler_cycles_total offset 2h)
          or absent(cloudsql_autoscaler_cycles_total)
        for: 10m
        labels:
          severity: warning

      - alert: CloudSQLAutoscalerInstancesUnread
        expr: cloudsql_autoscaler_instances_analyzed < cloudsql_autoscaler_instances_total
        for: 2h
        labels:
          severity: warning

      - alert: CloudSQLAutoscalerChangeFailed
        expr: |
          increase(cloudsql_autoscaler_scaling_operations_total{result="failed"}[1h]) > 0
          or (cloudsql_autoscaler_scaling_operations_total{result="failed"}
            unless cloudsql_autoscaler_scaling_operations_total{result="failed"} offset 1h)
        labels:
          severity: warning

      - alert: CloudSQLAutoscalerChangesWaiting
        expr: cloudsql_autoscaler_instances_scalable > 0
        for: 1d
        labels:
          severity: info
```

## What each rule catches

**CheckFailed.** A check ended with an error. The `error_type` label says which kind: `analysis_error`
when the project could not be read, `scaling_failed` when a change was refused or failed, `panic`
for a bug.

**NotChecking.** A daemon that has reported for at least two hours finished no check in that time,
or no daemon reports at all. The counter goes up after every check, failed ones too, so this means
the process is stuck or not being scraped. A daemon is not judged until it is two hours old, so a
new pod does not set this off. Keep the window at a few times `--interval`.

**InstancesUnread.** Some instances were listed but not analyzed. One that cannot be read is only
logged, so no error is counted for it. An instance on an
[unsupported machine type](/labs/cloudsql-autoscaler/machine-types/) also counts here and keeps
this rule firing, so leave the rule out if you have one.

**ChangeFailed.** A change to the instance in the `instance` label was refused or failed. A change
refused for [downtime](/labs/cloudsql-autoscaler/downtime/) counts as failed. Each one is also
counted in `errors_total`, so this rule only adds the name.

**ChangesWaiting.** In dry run, instances have needed a change for a day and nobody has applied it.
With `--dry-run=false` the same number is how many instances the last check set out to change.

## Limits

- `errors_total` and `scaling_operations_total` do not exist until the first error or change.
  `increase()` cannot see a series appear, which is why those rules have a second clause for it.
- The three `instances_` gauges are set only when a check reads the project. After a failed check
  they keep their last values, and they are 0 until the first check finishes.
- Counters restart at 0 when the process restarts.
- `absent()` is true only when no daemon reports at all. If one Prometheus scrapes several
  daemons, repeat that clause for each, with a label that tells them apart, such as
  `absent(cloudsql_autoscaler_cycles_total{namespace="team-a"})`.
- No metric says whether the daemon is in dry run. `/status` does.
