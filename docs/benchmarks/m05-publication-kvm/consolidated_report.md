# M05 KVM Guest RAM Sensitivity Report (Consolidated)

- **Generated (UTC):** `2026-12-20T08:00:40Z`
- **Predeclared Primary Stability Candidate:** **`config-c-128m`** (Silo 64 MiB cgroup, QEMU 128 MiB guest RAM)
- **Shared Artifact & Binary Parity:** **`PASS`**
- **Binary SHA-256(s):** `38059460184bd4e688993b9ab224f246e635c6925ab1dd8d106803d667dbd92a`

## 1. Configuration Verdicts

| Config | Silo Limit | Guest RAM | Candidate | Status | Data Integrity | Execution Reliability | Overall | Leftovers | Cleanup Errors | Failure Categories |
| :--- | ---: | ---: | :--- | :--- | :--- | :--- | :--- | ---: | ---: | :--- |
| `config-a-64m` | 64 MiB | 64 MiB | Comparison | `completed` | **FAIL** | **FAIL** | **FAIL** | 0 | 0 | guest_memory_panic=13 |
| `config-b-96m` | 64 MiB | 96 MiB | Comparison | `completed` | **PASS** | **PASS** | **PASS** | 0 | 0 | none |
| `config-c-128m` | 64 MiB | 128 MiB | Primary | `completed` | **PASS** | **PASS** | **PASS** | 0 | 0 | none |

## 2. Sequential Latency Comparison (`boot_to_ready` and `full_exit`, valid successes only)

| Config | Guest RAM | Workload | Metric | OK / Attempts | Fail | Timeout | Fail % | P50 (ms) | P95 (ms) |
| :--- | ---: | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| `config-a-64m` | 64 MiB | `qemu_kvm_microvm` | `boot_to_ready` | 100/100 | 0 | 0 | 0.00% | 2004.400 | 2016.179 |
| `config-a-64m` | 64 MiB | `qemu_kvm_microvm` | `full_exit` | 100/100 | 0 | 0 | 0.00% | 2035.980 | 2049.035 |
| `config-a-64m` | 64 MiB | `qemu_kvm_q35` | `boot_to_ready` | 100/100 | 0 | 0 | 0.00% | 1076.196 | 1087.651 |
| `config-a-64m` | 64 MiB | `qemu_kvm_q35` | `full_exit` | 100/100 | 0 | 0 | 0.00% | 1108.766 | 1121.193 |
| `config-a-64m` | 64 MiB | `silo_alpine` | `boot_to_ready` | 100/100 | 0 | 0 | 0.00% | 13.064 | 16.904 |
| `config-a-64m` | 64 MiB | `silo_alpine` | `full_exit` | 100/100 | 0 | 0 | 0.00% | 17.984 | 21.693 |
| `config-b-96m` | 96 MiB | `qemu_kvm_microvm` | `boot_to_ready` | 300/300 | 0 | 0 | 0.00% | 2006.089 | 2032.576 |
| `config-b-96m` | 96 MiB | `qemu_kvm_microvm` | `full_exit` | 300/300 | 0 | 0 | 0.00% | 2037.898 | 2063.986 |
| `config-b-96m` | 96 MiB | `qemu_kvm_q35` | `boot_to_ready` | 300/300 | 0 | 0 | 0.00% | 1074.216 | 1080.817 |
| `config-b-96m` | 96 MiB | `qemu_kvm_q35` | `full_exit` | 300/300 | 0 | 0 | 0.00% | 1107.710 | 1116.795 |
| `config-b-96m` | 96 MiB | `silo_alpine` | `boot_to_ready` | 300/300 | 0 | 0 | 0.00% | 13.142 | 18.028 |
| `config-b-96m` | 96 MiB | `silo_alpine` | `full_exit` | 300/300 | 0 | 0 | 0.00% | 18.135 | 22.938 |
| `config-c-128m` | 128 MiB | `qemu_kvm_microvm` | `boot_to_ready` | 300/300 | 0 | 0 | 0.00% | 2006.164 | 2032.752 |
| `config-c-128m` | 128 MiB | `qemu_kvm_microvm` | `full_exit` | 300/300 | 0 | 0 | 0.00% | 2037.673 | 2063.062 |
| `config-c-128m` | 128 MiB | `qemu_kvm_q35` | `boot_to_ready` | 300/300 | 0 | 0 | 0.00% | 1074.872 | 1085.108 |
| `config-c-128m` | 128 MiB | `qemu_kvm_q35` | `full_exit` | 300/300 | 0 | 0 | 0.00% | 1107.909 | 1117.824 |
| `config-c-128m` | 128 MiB | `silo_alpine` | `boot_to_ready` | 300/300 | 0 | 0 | 0.00% | 13.087 | 17.248 |
| `config-c-128m` | 128 MiB | `silo_alpine` | `full_exit` | 300/300 | 0 | 0 | 0.00% | 18.081 | 22.540 |

## 3. Synchronized Concurrent Memory (Verified Waves Only)

| Config | Guest RAM | Runtime | Concurrency | Verified / Total | Invalid | Median `VmRSS` (MiB) | Median `Pss` (MiB) |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: |
| `config-a-64m` | 64 MiB | `qemu_kvm_microvm` | 1 | 10/10 | 0 | 111.33 | 95.70 |
| `config-a-64m` | 64 MiB | `qemu_kvm_microvm` | 5 | 10/10 | 0 | 556.53 | 456.86 |
| `config-a-64m` | 64 MiB | `qemu_kvm_microvm` | 10 | 10/10 | 0 | 1113.29 | 903.45 |
| `config-a-64m` | 64 MiB | `qemu_kvm_q35` | 1 | 10/10 | 0 | 112.32 | 96.66 |
| `config-a-64m` | 64 MiB | `qemu_kvm_q35` | 5 | 5/10 | 5 | 561.55 | 461.57 |
| `config-a-64m` | 64 MiB | `qemu_kvm_q35` | 10 | 7/10 | 3 | 1123.13 | 912.27 |
| `config-a-64m` | 64 MiB | `silo_alpine` | 1 | 10/10 | 0 | 9.03 | 9.01 |
| `config-a-64m` | 64 MiB | `silo_alpine` | 5 | 10/10 | 0 | 45.91 | 15.40 |
| `config-a-64m` | 64 MiB | `silo_alpine` | 10 | 10/10 | 0 | 91.38 | 22.82 |
| `config-b-96m` | 96 MiB | `qemu_kvm_microvm` | 1 | 30/30 | 0 | 131.35 | 115.77 |
| `config-b-96m` | 96 MiB | `qemu_kvm_microvm` | 5 | 30/30 | 0 | 656.57 | 557.01 |
| `config-b-96m` | 96 MiB | `qemu_kvm_microvm` | 10 | 30/30 | 0 | 1311.58 | 1101.51 |
| `config-b-96m` | 96 MiB | `qemu_kvm_q35` | 1 | 30/30 | 0 | 134.19 | 118.47 |
| `config-b-96m` | 96 MiB | `qemu_kvm_q35` | 5 | 30/30 | 0 | 663.54 | 563.75 |
| `config-b-96m` | 96 MiB | `qemu_kvm_q35` | 10 | 30/30 | 0 | 1324.74 | 1114.07 |
| `config-b-96m` | 96 MiB | `silo_alpine` | 1 | 30/30 | 0 | 9.09 | 9.07 |
| `config-b-96m` | 96 MiB | `silo_alpine` | 5 | 30/30 | 0 | 45.69 | 15.27 |
| `config-b-96m` | 96 MiB | `silo_alpine` | 10 | 30/30 | 0 | 91.36 | 22.75 |
| `config-c-128m` | 128 MiB | `qemu_kvm_microvm` | 1 | 30/30 | 0 | 145.24 | 129.60 |
| `config-c-128m` | 128 MiB | `qemu_kvm_microvm` | 5 | 30/30 | 0 | 722.50 | 623.07 |
| `config-c-128m` | 128 MiB | `qemu_kvm_microvm` | 10 | 30/30 | 0 | 1441.59 | 1231.60 |
| `config-c-128m` | 128 MiB | `qemu_kvm_q35` | 1 | 30/30 | 0 | 145.31 | 129.68 |
| `config-c-128m` | 128 MiB | `qemu_kvm_q35` | 5 | 30/30 | 0 | 726.46 | 626.61 |
| `config-c-128m` | 128 MiB | `qemu_kvm_q35` | 10 | 30/30 | 0 | 1451.12 | 1240.53 |
| `config-c-128m` | 128 MiB | `silo_alpine` | 1 | 30/30 | 0 | 9.06 | 9.04 |
| `config-c-128m` | 128 MiB | `silo_alpine` | 5 | 30/30 | 0 | 45.73 | 15.33 |
| `config-c-128m` | 128 MiB | `silo_alpine` | 10 | 30/30 | 0 | 91.42 | 22.75 |

## 4. Throughput Comparison (Completed Jobs / Elapsed Seconds)

| Config | Guest RAM | Runtime | Concurrency | OK / Attempts | Fail | Timeout | Median Jobs/sec |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: |
| `config-a-64m` | 64 MiB | `qemu_kvm_microvm` | 1 | 10/10 | 0 | 0 | 0.49 |
| `config-a-64m` | 64 MiB | `qemu_kvm_microvm` | 5 | 50/50 | 0 | 0 | 1.62 |
| `config-a-64m` | 64 MiB | `qemu_kvm_microvm` | 10 | 100/100 | 0 | 0 | 1.69 |
| `config-a-64m` | 64 MiB | `qemu_kvm_q35` | 1 | 10/10 | 0 | 0 | 0.90 |
| `config-a-64m` | 64 MiB | `qemu_kvm_q35` | 5 | 47/50 | 3 | 0 | 2.76 |
| `config-a-64m` | 64 MiB | `qemu_kvm_q35` | 10 | 98/100 | 2 | 0 | 3.08 |
| `config-a-64m` | 64 MiB | `silo_alpine` | 1 | 10/10 | 0 | 0 | 53.67 |
| `config-a-64m` | 64 MiB | `silo_alpine` | 5 | 50/50 | 0 | 0 | 113.60 |
| `config-a-64m` | 64 MiB | `silo_alpine` | 10 | 100/100 | 0 | 0 | 111.51 |
| `config-b-96m` | 96 MiB | `qemu_kvm_microvm` | 1 | 30/30 | 0 | 0 | 0.49 |
| `config-b-96m` | 96 MiB | `qemu_kvm_microvm` | 5 | 150/150 | 0 | 0 | 1.62 |
| `config-b-96m` | 96 MiB | `qemu_kvm_microvm` | 10 | 300/300 | 0 | 0 | 1.69 |
| `config-b-96m` | 96 MiB | `qemu_kvm_q35` | 1 | 30/30 | 0 | 0 | 0.90 |
| `config-b-96m` | 96 MiB | `qemu_kvm_q35` | 5 | 150/150 | 0 | 0 | 2.76 |
| `config-b-96m` | 96 MiB | `qemu_kvm_q35` | 10 | 300/300 | 0 | 0 | 3.07 |
| `config-b-96m` | 96 MiB | `silo_alpine` | 1 | 30/30 | 0 | 0 | 52.05 |
| `config-b-96m` | 96 MiB | `silo_alpine` | 5 | 150/150 | 0 | 0 | 110.63 |
| `config-b-96m` | 96 MiB | `silo_alpine` | 10 | 300/300 | 0 | 0 | 110.25 |
| `config-c-128m` | 128 MiB | `qemu_kvm_microvm` | 1 | 30/30 | 0 | 0 | 0.49 |
| `config-c-128m` | 128 MiB | `qemu_kvm_microvm` | 5 | 150/150 | 0 | 0 | 1.63 |
| `config-c-128m` | 128 MiB | `qemu_kvm_microvm` | 10 | 300/300 | 0 | 0 | 1.69 |
| `config-c-128m` | 128 MiB | `qemu_kvm_q35` | 1 | 30/30 | 0 | 0 | 0.90 |
| `config-c-128m` | 128 MiB | `qemu_kvm_q35` | 5 | 150/150 | 0 | 0 | 2.75 |
| `config-c-128m` | 128 MiB | `qemu_kvm_q35` | 10 | 300/300 | 0 | 0 | 3.07 |
| `config-c-128m` | 128 MiB | `silo_alpine` | 1 | 30/30 | 0 | 0 | 53.42 |
| `config-c-128m` | 128 MiB | `silo_alpine` | 5 | 150/150 | 0 | 0 | 112.81 |
| `config-c-128m` | 128 MiB | `silo_alpine` | 10 | 300/300 | 0 | 0 | 109.91 |

## 5. Artifact Hash Parity

- `busybox_sha256`: `7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`
- `initrd_barrier_sha256`: `720d4c1ff1703eab7723511738d0c0dd3816fe088537957baa5e4415f85aa99f`
- `initrd_fast_sha256`: `d8bf3fee12f04bb1b23852e943d1455fa1ca675f4a2ccbe525579ee70ba4b720`
- `kernel_sha256`: `65d640f2b04cfe36a714240a966071596b19fa60a0a9652ec76ab3a67993a823`
