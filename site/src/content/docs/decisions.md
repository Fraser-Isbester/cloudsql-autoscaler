---
title: How it decides
description: Which numbers are read, when an instance moves, and how far.
---

## What it reads

For each instance, CPU and memory utilization from Cloud Monitoring, averaged over five-minute
steps. It takes the 95th percentile (P95) of each: the level that use stays under 95% of the time.
A short spike does not move it. A load that lasts more than 5% of the period, about 3.5 hours in
three days, does.

## When it moves

- **Up** when P95 of CPU *or* memory is above the upper threshold.
- **Down** when P95 of CPU *and* memory is below the lower threshold.
- Otherwise it stays.

`--profile` sets the thresholds and the period:

<!-- generated: profiles -->

| Profile | Scales up above | Scales down below | Looks back |
| --- | --- | --- | --- |
| `default` | 80% | 50% | 3 days |
| `conservative` | 90% | 30% | 14 days |
| `aggressive` | 70% | 60% | 3 days |

<!-- end generated -->

An unknown profile name is treated as `default`.

## When it holds instead

**It would bounce.** Before moving down, it works out what the same load would be on the smaller
size. If that is above the upper threshold, it stays. Most sizes halve, so with the default profile
an instance usually has to be below 40%, not 50%, to move down.

**There is too little data.** With fewer than ten samples of CPU, it does nothing. With fewer than
ten samples of memory, it will not move down, because missing data does not mean idle.

**There is no next size.** The instance is already the largest or smallest of
[its family](/labs/cloudsql-autoscaler/machine-types/).

## How far it moves

One size within the same family. It never switches families or editions.
[Custom sizes](/labs/cloudsql-autoscaler/machine-types/#custom-sizes) are calculated.

## After a change

:::caution
Utilization is a share of the machine's size, and the lookback period does not restart when the size
changes. An instance that was just moved up still shows its old, high P95 for almost the whole
period, and the next run will want to move it up again. The same happens on the way down.
:::

So after applying a change, wait for the period to pass before applying another to the same
instance. This matters most in [daemon mode](/labs/cloudsql-autoscaler/daemon/), which checks every
30 minutes.
