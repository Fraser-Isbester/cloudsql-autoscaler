---
title: Get started
description: Install cloudsql-autoscaler, see what it would change, then let it.
---

cloudsql-autoscaler looks at every Cloud SQL instance in a Google Cloud project and says which
should be one size larger or smaller. With your permission it makes the change.

## Install

With Go 1.26 or newer:

```sh
go install github.com/fraser-isbester/cloudsql-autoscaler/cmd/cloudsql-autoscaler@latest
```

Or use the [container image](/labs/cloudsql-autoscaler/daemon/#in-a-container).

## Give it access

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

## See what it would do

```sh
cloudsql-autoscaler --project my-project
```

This changes nothing. It prints one line for each instance: its size, what it would do and the
size it would move to. To look at only some instances, name them:

```sh
cloudsql-autoscaler --project my-project --instance orders --instance billing
```

[How it decides](/labs/cloudsql-autoscaler/decisions/) explains the answer. `--output json` includes
the reason for each instance.

## Make the changes

```sh
cloudsql-autoscaler --project my-project --instance orders --dry-run=false
```

It resizes one instance at a time and waits for each to finish. A change that would cause
[downtime](/labs/cloudsql-autoscaler/downtime/) is refused unless you also pass `--force`.

Each run moves an instance by one size at most. Wait for the lookback period, three days by
default, before you apply again to the same instance:
[the numbers from before the change still count](/labs/cloudsql-autoscaler/decisions/#after-a-change).
