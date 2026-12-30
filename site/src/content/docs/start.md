---
title: Get started
description: Install cloudsql-autoscaler, run it and apply a change.
---

cloudsql-autoscaler looks at every Cloud SQL instance in a Google Cloud project and reports
which should be one size larger or smaller. It can also make the change.

## Install

With Go 1.26 or newer:

```sh
go install github.com/fraser-isbester/cloudsql-autoscaler/cmd/cloudsql-autoscaler@latest
```

Or use the [container image](/labs/cloudsql-autoscaler/daemon/#container-image).

## Permissions

It uses [Application Default Credentials](https://docs.cloud.google.com/docs/authentication/application-default-credentials).
On your own machine:

```sh
gcloud auth application-default login
```

The account needs these roles on the project:

| Role | For |
| --- | --- |
| `roles/monitoring.viewer` | reading CPU and memory use |
| `roles/cloudsql.viewer` | a dry run |
| `roles/cloudsql.editor` | making changes, instead of the viewer role |

The project also needs the Cloud SQL Admin and Cloud Monitoring APIs turned on.
[Permissions](/labs/cloudsql-autoscaler/permissions/) lists the exact permissions, for a narrower role.

## Dry run

```sh
cloudsql-autoscaler --project my-project
```

This changes nothing. It prints one line for each instance: its size, what it would do and the
size it would move to. To look at only some instances, name them:

```sh
cloudsql-autoscaler --project my-project --instance orders --instance billing
```

[Scaling rules](/labs/cloudsql-autoscaler/scaling/) explains the result. `--output json` includes
the reason for each instance.

## Apply changes

```sh
cloudsql-autoscaler --project my-project --instance orders --dry-run=false
```

It resizes one instance at a time and waits for each to finish. A change that would cause
[downtime](/labs/cloudsql-autoscaler/downtime/) is refused unless you also pass `--force`.

Each run moves an instance by one size, so name each instance only once: with `--force`, one that is
named twice can move twice. Wait for the lookback period, three days by
default, before you apply again to the same instance:
[the numbers from before the change still count](/labs/cloudsql-autoscaler/scaling/#repeated-changes).
