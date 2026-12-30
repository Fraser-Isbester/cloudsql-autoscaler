---
title: Troubleshooting
description: Common errors and warnings, what causes them and how to fix them.
---

Messages are quoted as the tool prints them on standard error, so you can search for the one you see.

## The project cannot be determined

`project not specified and could not determine default: unable to determine project ID from Application Default Credentials`

There was no `--project`, no metadata server and no `GOOGLE_CLOUD_PROJECT` variable. The project set
in `gcloud config` is not used. Pass `--project`, or set the variable.

## No credentials

The run stops with `failed to create Cloud SQL service` or `failed to create metrics client`, and
the daemon with `failed to create daemon`. Google's own message follows. On your machine, run
`gcloud auth application-default login`. In a container, mount a credentials file or attach a
service account, as in [Daemon mode](/labs/cloudsql-autoscaler/daemon/#container-image).

## Permission denied, or an API is turned off

`failed to list instances` means the account cannot list Cloud SQL instances, or the Cloud SQL
Admin API is off. `failed to fetch CPU metrics` or `failed to fetch memory metrics` means the same
for Cloud Monitoring. Google's reply follows the message and names the missing permission or API.
Grant the roles in [Permissions](/labs/cloudsql-autoscaler/start/#permissions).

`failed to update instance machine type` with a permission error: changes need `roles/cloudsql.editor`.

## An instance is missing from the results

`Warning: failed to get details for instance <name>: unknown machine type <type>`

Its machine type is not in the [supported list](/labs/cloudsql-autoscaler/machine-types/). The
instance is skipped: it counts in the total but not as analyzed. `Error analyzing instance <name>`
means its metrics could not be read, and it is left out the same way. Named with `--instance`,
either one is listed as `ERROR` with the warning `Analysis failed`.

## An instance stays although it looks idle

Read the `reason` in `--output json`. The table shows `OK` in each of these cases:

- `Insufficient metrics data for analysis`: fewer than ten CPU samples in the lookback period.
- `Insufficient memory metrics data to scale down`: CPU is low but there are fewer than ten memory
  samples. Missing data is not treated as idle.
- `Holding size`: the same load would be above the upper threshold on the smaller size.
- `Cannot scale down` or `Cannot scale up`: it is already the smallest or largest of its family.

[Scaling rules](/labs/cloudsql-autoscaler/scaling/#exceptions) explains each.

## Nothing changes

The status is `DRY-RUN`, or the daemon logs `Dry-run mode: would scale`. Every run is a dry run
until you pass `--dry-run=false`. On Kubernetes, that is the `dry-run` key in
[the ConfigMap](/labs/cloudsql-autoscaler/kubernetes/#turn-off-dry-run).

## A change is refused because of downtime

`scaling operation would cause downtime: <reason>. Use --force to proceed`

The instance is on the Enterprise edition, or on Enterprise Plus and was updated too recently. Its
status is `FAILED` and the run exits with code 1, after handling the other instances.
[Downtime](/labs/cloudsql-autoscaler/downtime/) lists the rules. Wait, or name that instance and
pass `--force`.

## Google rejects the new size

`failed to update instance machine type` means Google refused the request, and
`machine type update operation failed` that it started and did not finish. The usual cause is a size
that the region, edition or database does not offer. Google's reply follows the message.

## The daemon resizes the same instance again

With `--dry-run=false`, the daemon can move an instance several sizes in a row, because
measurements from before a change still count. This is
[issue 30](https://github.com/fraser-isbester/cloudsql-autoscaler/issues/30), not fixed yet. Keep the
daemon in dry run and apply changes with single runs. See
[Repeated changes](/labs/cloudsql-autoscaler/scaling/#repeated-changes).

## The daemon logs `Autoscaling cycle failed`

One check could not read the project, or a change it tried was refused or failed. The daemon keeps
running and tries again at the next interval. The cause follows the message. To notice it, alert on `cloudsql_autoscaler_errors_total`,
as in [Alerts](/labs/cloudsql-autoscaler/alerts/).

## Exit code 1

`some instances had errors` means an instance named with `--instance` could not be read or changed.
`some instances had errors during scaling` means a change failed when looking at the whole project.
The `error` field for that instance in the JSON says why. Bad arguments also exit with code 1.
