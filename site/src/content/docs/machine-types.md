---
title: Machine types
description: Supported sizes, and how custom sizes are calculated.
---

An instance moves to the next or previous size in its row. An instance on a type that is not here is
skipped with a warning, and counts in the total but not as analyzed.

<!-- generated: types -->

| Family | Sizes, as vCPUs / GB of memory |
| --- | --- |
| `db-e2-highmem` | 2 / 16 → 4 / 32 → 8 / 64 → 16 / 128 |
| `db-e2-standard` | 2 / 8 → 4 / 16 → 8 / 32 → 16 / 64 → 32 / 128 |
| `db-f1-micro` | 1 / 0.6 |
| `db-g1-small` | 1 / 1.7 |
| `db-n1-highmem` | 2 / 13 → 4 / 26 → 8 / 52 → 16 / 104 → 32 / 208 → 64 / 416 → 96 / 624 |
| `db-n1-standard` | 1 / 3.75 → 2 / 7.5 → 4 / 15 → 8 / 30 → 16 / 60 → 32 / 120 → 64 / 240 → 96 / 360 |
| `db-n2-highmem` | 2 / 16 → 4 / 32 → 8 / 64 → 16 / 128 → 32 / 256 → 48 / 384 → 64 / 512 → 80 / 640 → 96 / 768 → 128 / 864 |
| `db-n2-standard` | 2 / 8 → 4 / 16 → 8 / 32 → 16 / 64 → 32 / 128 → 48 / 192 → 64 / 256 → 80 / 320 → 96 / 384 → 128 / 512 |
| `db-perf-optimized-N` | 2 / 16 → 4 / 32 → 8 / 64 → 16 / 128 |

<!-- end generated -->

The list is part of the tool and is not read from Google Cloud. It can contain types that your
region, edition or database does not offer. Google then rejects the change, and the instance stays as
it is.

## Custom sizes

`db-custom-<vCPUs>-<MB>` has no fixed list, so the next size is calculated.

**Up** changes one thing at a time. With 4 GB per vCPU or less, memory grows by half. With more, vCPUs
grow by half. This does not depend on which of the two was busy, so an instance short of CPU may get
memory first.

**Down** takes about a third off both.

vCPUs are kept to 1 or an even number up to 96, and memory to between 0.9 and 6.5 GB per vCPU in steps
of 256 MB.
