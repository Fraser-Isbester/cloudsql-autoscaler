---
title: Permissions
description: The API calls the tool makes, the IAM permissions they need, and a custom role.
---

The [predefined roles](/labs/cloudsql-autoscaler/start/#permissions) are the quickest way to grant
access. This page lists what the tool calls, for when you want a narrower role.

## What it calls

| API call | Permission | Needed for |
| --- | --- | --- |
| Cloud SQL Admin `instances.list` | `cloudsql.instances.list` | dry run |
| Cloud SQL Admin `instances.get` | `cloudsql.instances.get` | dry run |
| Cloud SQL Admin `operations.list` | `cloudsql.instances.get`, `cloudsql.instances.list` | dry run |
| Cloud Monitoring `timeSeries.list` | `monitoring.timeSeries.list` | dry run |
| Cloud SQL Admin `instances.update` | `cloudsql.instances.update` | changes only |
| Cloud SQL Admin `operations.get` | `cloudsql.instances.get` | changes only |

`operations.list` reads the time of the last update, for the
[downtime check](/labs/cloudsql-autoscaler/downtime/). `operations.get` waits for a change to finish.
On Google Cloud the tool also asks the metadata server for the project. That needs no permission.

## Predefined roles

| Role | Covers |
| --- | --- |
| `roles/monitoring.viewer` | `monitoring.timeSeries.list` |
| `roles/cloudsql.viewer` | the Cloud SQL permissions for a dry run |
| `roles/cloudsql.editor` | the same, and `cloudsql.instances.update` |

## Custom role

Three permissions are enough for a dry run:

```sh
gcloud iam roles create cloudsqlAutoscaler --project my-project \
  --title "cloudsql-autoscaler" \
  --permissions cloudsql.instances.list,cloudsql.instances.get,monitoring.timeSeries.list
```

To let it make changes, add one more:

```sh
gcloud iam roles update cloudsqlAutoscaler --project my-project \
  --add-permissions cloudsql.instances.update
```

Grant the role to the account that runs the tool:

```sh
gcloud projects add-iam-policy-binding my-project \
  --member "serviceAccount:cloudsql-autoscaler@my-project.iam.gserviceaccount.com" \
  --role projects/my-project/roles/cloudsqlAutoscaler
```

## APIs

The project needs the Cloud SQL Admin and Cloud Monitoring APIs:

```sh
gcloud services enable sqladmin.googleapis.com monitoring.googleapis.com --project my-project
```

## Credentials

The tool uses
[Application Default Credentials](https://docs.cloud.google.com/docs/authentication/application-default-credentials).
On your own machine, see [Get started](/labs/cloudsql-autoscaler/start/#permissions). On a cluster,
see the [Kubernetes service account](/labs/cloudsql-autoscaler/kubernetes/#service-account).
