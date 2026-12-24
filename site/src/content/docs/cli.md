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

`--output json` ends with one JSON document. Progress messages come before it on standard output, so
cut them off before parsing:

```sh
cloudsql-autoscaler --project my-project --output json | sed -n '/^{/,$p' | jq .
```

<!-- generated: json -->

```json
{
  "project_id": "acme-prod",
  "total_instances": 4,
  "analyzed_instances": 4,
  "scaling_results": [
    {
      "instance": "orders",
      "current_type": "db-perf-optimized-N-4",
      "current_cpu": 4,
      "current_memory_gb": 32,
      "recommended_type": "db-perf-optimized-N-8",
      "action": "scale_up",
      "reason": "High resource utilization detected (CPU P95: 91.4%, Memory P95: 68.3%)",
      "applied": false,
      "timestamp": "2026-12-24T09:00:00Z"
    },
    {
      "instance": "sessions",
      "current_type": "db-perf-optimized-N-8",
      "current_cpu": 8,
      "current_memory_gb": 64,
      "recommended_type": "db-perf-optimized-N-4",
      "action": "scale_down",
      "reason": "Low resource utilization detected (CPU P95: 12.1%, Memory P95: 27.4%)",
      "applied": false,
      "timestamp": "2026-12-24T09:00:00Z"
    },
    {
      "instance": "billing",
      "current_type": "db-custom-8-32768",
      "current_cpu": 8,
      "current_memory_gb": 32,
      "recommended_type": "db-custom-6-21760",
      "action": "scale_down",
      "reason": "Low resource utilization detected (CPU P95: 18.7%, Memory P95: 31.2%)",
      "downtime_warning": "Enterprise edition requires downtime for all scaling operations",
      "applied": false,
      "timestamp": "2026-12-24T09:00:00Z"
    },
    {
      "instance": "search",
      "current_type": "db-perf-optimized-N-8",
      "current_cpu": 8,
      "current_memory_gb": 64,
      "action": "no_action",
      "reason": "Current utilization is within target range (CPU: 62.2%, Memory: 58.8%)",
      "applied": false,
      "timestamp": "2026-12-24T09:00:00Z"
    }
  ],
  "profile": "default",
  "dry_run": true,
  "timestamp": "2026-12-24T09:00:00Z"
}
```

<!-- end generated -->

`error` is there when something failed. `applied` is true only after a finished change.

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
```
