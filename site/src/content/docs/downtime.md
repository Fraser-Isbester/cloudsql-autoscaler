---
title: Downtime
description: Which changes interrupt connections, and what --force does.
---

Changing the size of an instance can restart it. cloudsql-autoscaler works out whether that is
expected and refuses the change unless you pass `--force`.

| Edition | Downtime expected |
| --- | --- |
| Enterprise | always |
| Enterprise Plus, moving up | within 30 minutes of the last update |
| Enterprise Plus, moving down | within 3 hours of the last update |

Otherwise an Enterprise Plus change is expected to have
[near-zero downtime](https://docs.cloud.google.com/sql/docs/availability). Connections can still
drop for a moment, so clients should reconnect.

"Last update" is the newest finished update of any kind among the instance's 50 most recent
operations. Changing a flag counts, so the tool may be more careful than it has to be. If the
operations cannot be read, it assumes there was no update.

## Output and `--force`

A dry run marks the instance with `Downtime expected`, and the JSON says why. Without `--force`,
applying it fails for that instance, carries on with the others and exits with code 1:

```text
scaling operation would cause downtime: Enterprise edition requires downtime for all scaling operations. Use --force to proceed
```

`--force` applies to every instance in the run. To accept downtime for one database only, name it:

```sh
cloudsql-autoscaler --project my-project --instance billing --dry-run=false --force
```

There is no maintenance window setting. The change starts when you run the command.
