
### Control API, client cross-mac (4878 requests in 150 s, 32.5 req/s)

| operation | count | min | median | p95 | p99 | max | errors |
|---|---|---|---|---|---|---|---|
| createProject | 245 | 32.3 | 45.5 | 64.9 | 82.5 | 118.1 | 0 |
| createWorkerEnrollmentCode | 276 | 28.8 | 44.9 | 64.5 | 77.8 | 108.3 | 276 |
| getProject | 504 | 29.2 | 44.1 | 62.0 | 82.9 | 115.2 | 0 |
| getSession | 498 | 26.8 | 44.2 | 61.7 | 74.7 | 93.4 | 0 |
| listConfigScopes | 724 | 29.7 | 44.9 | 62.4 | 74.9 | 122.9 | 0 |
| listProjects | 461 | 30.6 | 45.8 | 65.7 | 79.2 | 130.0 | 0 |
| listRevisionFiles | 472 | 48.0 | 67.3 | 92.8 | 115.7 | 146.0 | 0 |
| listRevisions | 713 | 29.3 | 45.5 | 67.6 | 83.9 | 121.4 | 0 |
| listTenants | 228 | 30.4 | 44.5 | 60.0 | 68.4 | 79.2 | 0 |
| listWorkers | 757 | 31.9 | 46.3 | 65.1 | 77.2 | 88.4 | 0 |
| **all** | 4878 | 26.8 | 46.3 | 71.0 | 89.7 | 146.0 | 276 |
| reads (GET) | 4357 | 26.8 | 46.5 | 72.0 | 90.8 | 146.0 | 0 |
| writes (POST) | 521 | 28.8 | 45.4 | 64.8 | 79.4 | 118.1 | 276 |

Errors: createWorkerEnrollmentCode 429 too_many_enrollment_codes x276

### Control API, client same-mac (6316 requests in 150 s, 42.1 req/s)

| operation | count | min | median | p95 | p99 | max | errors |
|---|---|---|---|---|---|---|---|
| createProject | 325 | 6.5 | 10.2 | 15.1 | 19.1 | 22.2 | 0 |
| createWorkerEnrollmentCode | 276 | 5.5 | 9.3 | 14.1 | 16.3 | 17.6 | 271 |
| getProject | 677 | 5.4 | 8.8 | 13.5 | 16.3 | 21.4 | 0 |
| getSession | 608 | 4.9 | 8.5 | 12.8 | 15.4 | 17.7 | 0 |
| listConfigScopes | 968 | 5.7 | 9.5 | 13.8 | 17.3 | 21.2 | 0 |
| listProjects | 589 | 5.6 | 9.4 | 13.8 | 16.5 | 18.9 | 0 |
| listRevisionFiles | 652 | 21.4 | 31.3 | 44.3 | 50.5 | 61.4 | 0 |
| listRevisions | 953 | 5.6 | 9.5 | 14.1 | 16.5 | 27.1 | 0 |
| listTenants | 302 | 5.3 | 8.9 | 13.3 | 15.4 | 17.8 | 0 |
| listWorkers | 966 | 6.1 | 9.8 | 15.2 | 17.4 | 20.8 | 0 |
| **all** | 6316 | 4.9 | 9.6 | 31.5 | 41.3 | 61.4 | 271 |
| reads (GET) | 5715 | 4.9 | 9.6 | 32.1 | 41.8 | 61.4 | 0 |
| writes (POST) | 601 | 5.5 | 9.8 | 14.6 | 17.6 | 22.2 | 271 |

Errors: createWorkerEnrollmentCode 429 too_many_enrollment_codes x271

### Event reflection (config.published on an open GET /v1/events stream)

120 changes committed (HTTP status of the rollback: 202), 120 events matched on the stream.

| measure | n | min | median | p95 | max |
|---|---|---|---|---|---|
| request sent -> event read (ms) | 120 | 65.3 | 208.7 | 301.3 | 317.4 |
| response read -> event read (ms) | 120 | -48.8 | -14.9 | -4.7 | -4.4 |
| rollback request duration (ms) | 120 | 72.1 | 225.0 | 336.3 | 361.4 |

### Memory, idle (353 s, 108 container samples, 18 host samples)

| what | min | median | max | unit |
|---|---|---|---|---|
| container control (docker stats) | 33.4 | 95.8 | 160.4 | MiB |
| container db (docker stats) | 133.1 | 133.9 | 142.7 | MiB |
| **sum control + db** | 167.2 | 230.0 | 294.2 | MiB |
| Docker VM process RSS (ps) | 1677 | 1756 | 2015 | MiB |
| Docker VM process footprint (top MEM) | 1790 | 1816 | 1817 | MiB |
| other Docker Desktop host processes, RSS sum | 559 | 790 | 857 | MiB |
| inside the VM: MemTotal - MemAvailable | 932 | 1017 | 1120 | MiB |
| inside the VM: MemTotal | 7934 | | | MiB |

Container CPU (docker stats): mean 1.25%, max 4.6%.

### Memory, load-same-mac (155 s, 46 container samples, 8 host samples)

| what | min | median | max | unit |
|---|---|---|---|---|
| container control (docker stats) | 101.7 | 105.1 | 277.9 | MiB |
| container db (docker stats) | 163.9 | 164.8 | 165.6 | MiB |
| **sum control + db** | 266.5 | 269.9 | 442.5 | MiB |
| Docker VM process RSS (ps) | 1762 | 1912 | 1944 | MiB |
| Docker VM process footprint (top MEM) | 2014 | 2024 | 2025 | MiB |
| other Docker Desktop host processes, RSS sum | 710 | 725 | 769 | MiB |
| inside the VM: MemTotal - MemAvailable | 1095 | 1139 | 1286 | MiB |
| inside the VM: MemTotal | 7934 | | | MiB |

Container CPU (docker stats): mean 12.40%, max 25.3%.
