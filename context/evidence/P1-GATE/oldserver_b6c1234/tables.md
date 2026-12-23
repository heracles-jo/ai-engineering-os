## Per scenario (seconds, save complete on source -> applied on target)

| scenario | dir | n | min | mean | median | P95 | max | >30 s | success | content identical |
|---|---|---|---|---|---|---|---|---|---|---|
| s1_create | A>B | 10 | 3.94 | 6.09 | 5.38 | 11.10 | 11.10 | 0 | 10/10 (100.0%) | 10/10 |
| s1_create | B>A | 10 | 4.16 | 8.03 | 8.17 | 13.12 | 13.12 | 0 | 10/10 (100.0%) | 10/10 |
| s1_create | both | 20 | 3.94 | 7.06 | 6.29 | 11.10 | 13.12 | 0 | 20/20 (100.0%) | 20/20 |
| s2_modify | A>B | 10 | 4.33 | 8.29 | 9.01 | 11.42 | 11.42 | 0 | 10/10 (100.0%) | 10/10 |
| s2_modify | B>A | 10 | 3.23 | 6.41 | 5.74 | 10.72 | 10.72 | 0 | 10/10 (100.0%) | 10/10 |
| s2_modify | both | 20 | 3.23 | 7.35 | 7.30 | 10.72 | 11.42 | 0 | 20/20 (100.0%) | 20/20 |
| s12_keepsaving | A>B | 10 | 8.79 | 12.15 | 12.22 | 14.60 | 14.60 | 0 | 10/10 (100.0%) | 10/10 |
| s12_keepsaving | B>A | 10 | 9.48 | 13.02 | 12.42 | 17.52 | 17.52 | 0 | 10/10 (100.0%) | 10/10 |
| s12_keepsaving | both | 20 | 8.79 | 12.59 | 12.22 | 16.73 | 17.52 | 0 | 20/20 (100.0%) | 20/20 |

## Overall, scenarios 1-7 and 11 (normal online)

| scenario | dir | n | min | mean | median | P95 | max | >30 s | success | content identical |
|---|---|---|---|---|---|---|---|---|---|---|
| overall | A>B | 20 | 3.94 | 7.19 | 6.97 | 11.10 | 11.42 | 0 | 20/20 (100.0%) | 20/20 |
| overall | B>A | 20 | 3.23 | 7.22 | 6.69 | 10.72 | 13.12 | 0 | 20/20 (100.0%) | 20/20 |
| overall | both | 40 | 3.23 | 7.20 | 6.97 | 11.10 | 13.12 | 0 | 40/40 (100.0%) | 40/40 |
| gRPC (A and B auto) | both | 40 | 3.23 | 7.20 | 6.97 | 11.10 | 13.12 | 0 | 40/40 (100.0%) | 40/40 |

Stages (overall): save->publish median 3.31 P95 4.20 max 4.81; publish->applied median 3.31 P95 7.75 max 8.93

## Clock offset (Mac 2 minus Mac 1, min-RTT of 40 round trips, every 60 s)

samples 32, offset 2098.7 to 2100.6 ms, uncertainty 2.46 to 3.97 ms, steps over 50 ms between samples: 0

## Resources

| period | process | wall s | CPU s | CPU % | RSS min / median / max (MiB) |
|---|---|---|---|---|---|
| measurement_s1_s7 | Worker A | 596 | 6.80 | 1.14 | 34.7 / 38.7 / 39.1 |
| measurement_s1_s7 | Worker B | 595 | 8.40 | 1.41 | 30.2 / 32.0 / 32.3 |
