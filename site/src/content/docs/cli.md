---
title: Command reference
description: Every flag, the JSON output and exit codes.
---

There is one command and no subcommands. There is no configuration file.

## Project and credentials

Without `--project`, the project comes from the metadata server on Google Cloud, or else from the
`GOOGLE_CLOUD_PROJECT` variable. The project set in `gcloud config` is not used.

## Statuses

| Status | Means |
| --- | --- |
| `OK` | No change needed, or none possible. The JSON says which |
| `DRY-RUN` | It would change this instance |
| `SUCCESS` | Changed |
| `FAILED` | The change was refused or did not work |

An instance that cannot be read is left out when looking at the whole project. When named with
`--instance`, it is listed as `ERROR`.

## Exit codes

| Code | Means |
| --- | --- |
| 0 | It worked, whether or not anything needs changing |
| 1 | Bad arguments, no access, or a change that failed |

## JSON

`--output json` prints one JSON document on standard output. Progress messages and warnings go to
standard error, so the output can be piped straight into a parser:

```sh
cloudsql-autoscaler --project my-project --output json | jq .
```

The document describes the run:

| Field | Meaning |
| --- | --- |
| `project_id` | The project |
| `total_instances` | Instances in the project, or the number named with `--instance` |
| `analyzed_instances` | Instances that could be read |
| `scaling_results` | One entry for each instance, described below |
| `profile` | The scaling profile |
| `dry_run` | Whether this was a dry run |
| `timestamp` | When the run ended |

Each entry in `scaling_results`:

| Field | Meaning |
| --- | --- |
| `instance` | Name of the instance |
| `current_type` | Its machine type before the run |
| `current_cpu` | vCPUs of that type |
| `current_memory_gb` | Memory of that type, in GB |
| `recommended_type` | The type to move to. Left out if there is none |
| `action` | `scale_up`, `scale_down`, `no_action` or `error` |
| `reason` | Why, with the P95 values where they decided it |
| `downtime_warning` | Why downtime is expected. Left out if it is not |
| `applied` | `true` only after a finished change |
| `error` | What failed. Left out if nothing did |
| `timestamp` | When this instance was handled |

<!-- Generated from --help by labs-cli-docs. Do not edit below. -->

## cloudsql-autoscaler

```text wrap
cloudsql-autoscaler analyzes Cloud SQL instance metrics and automatically
scales instances based on CPU and memory utilization patterns.

It supports both Enterprise and Enterprise Plus editions with awareness
of scaling constraints and downtime implications.

Usage:
  cloudsql-autoscaler [flags]

Flags:
      --daemon              Run in continuous daemon mode
      --dry-run             Show what would be done without making changes (default true)
      --force               Apply scaling operations that cause downtime (Enterprise edition, or inside the Enterprise Plus intervals)
  -h, --help                help for cloudsql-autoscaler
      --http-port int       HTTP port for health checks and metrics (default 8080)
      --instance strings    Instance name(s) to analyze (analyzes all if not specified)
      --interval duration   Interval between autoscaling checks in daemon mode (default 30m0s)
      --metrics             Enable Prometheus metrics endpoint (default true)
      --output string       Output format (table, json) (default "table")
      --profile string      Scaling profile (default, conservative, aggressive) (default "default")
      --project string      GCP project ID (uses ADC default if not specified)
  -v, --version             version for cloudsql-autoscaler
```
