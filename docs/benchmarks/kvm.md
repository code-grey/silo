# Silo vs. KVM/QEMU Bare-Metal Benchmark Report

- **Timestamp (UTC):** `2026-12-19T16:10:31Z`
- **Commit:** `9b18330`
- **Host Kernel:** `7.3.9-300.fc45.x86_64` (`x86_64`)
- **CPU:** `Intel(R) Pentium(R) CPU 4405U @ 2.10GHz` (4 vCPUs)
- **Host RAM:** `7.22 GiB`
- **KSM (`/sys/kernel/mm/ksm/run`):** `0`
- **QEMU:** `QEMU emulator version 11.1.3 (qemu-11.1.3-1.fc45)`
- **Memory Limit Parity:** `64 MiB` (`-m 64m` vs. `-m 64M`)

## 1. Disk / Artifact Footprint

| Runtime | Binary | Guest Artifact | Total |
| :--- | ---: | ---: | ---: |
| `silo` (static) | `9.27 MiB` | Alpine `3.21.3` rootfs (~10 MiB extracted) | ~19.3 MiB |
| `qemu-kvm` | `26.37 MiB` (`qemu-system-x86_64`) | `vmlinuz-virt` (`11.20 MiB`) + tiny initrd (`0.90 MiB`) | ~38.5 MiB |

## 2. Cold Exec Latency (`20` runs, `2` warmup)

| Workload | Metric | Fail | Min | Mean | Median (P50) | P95 | P99 | Max | StdDev |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `silo_alpine` | boot-to-ready (ms) | 0 | 35.05 | 37.83 | 37.50 | 42.21 | 43.24 | 43.50 | 2.25 |
| `silo_alpine` | full exit (ms) | 0 | 40.42 | 43.16 | 42.70 | 48.44 | 48.56 | 48.59 | 2.50 |
| `qemu_kvm_q35` | boot-to-ready (ms) | 20 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| `qemu_kvm_q35` | full exit (ms) | 20 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| `qemu_kvm_microvm` | boot-to-ready (ms) | 20 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| `qemu_kvm_microvm` | full exit (ms) | 20 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |

## 3. Single Idle Instance Memory (Median of `3` trials, `sleep 4`)

| Runtime | Full Tree `VmRSS` | Full Tree `Pss` | Host `MemAvailable` Drop |
| :--- | ---: | ---: | ---: |
| `silo_alpine` | `9.01 MiB` (`9224.00 KiB`) | `8.99 MiB` (`9208.00 KiB`) | `0.66 MiB` |
| `qemu_kvm_q35` | `0.00 MiB` (`0.00 KiB`) | `0.00 MiB` (`0.00 KiB`) | `-6.95 MiB` |
| `qemu_kvm_microvm` | `0.00 MiB` (`0.00 KiB`) | `0.00 MiB` (`0.00 KiB`) | `-7.29 MiB` |

## 4. Concurrent Density (`sleep 4`, zero network)

| Wave | Runtime | Wall Time (ms) | Total `VmRSS` | Total `Pss` | `MemAvailable` Drop |
| :--- | :--- | ---: | ---: | ---: | ---: |
| 5× | `silo_alpine` | 4117.89 | `44.77 MiB` | `14.62 MiB` | `11.29 MiB` |
| 5× | `qemu_kvm_q35` | 1680.23 | `0.00 MiB` | `0.00 MiB` | `-19.99 MiB` |
| 5× | `qemu_kvm_microvm` | 1691.34 | `0.00 MiB` | `0.00 MiB` | `-17.04 MiB` |
| 10× | `silo_alpine` | 4228.55 | `90.60 MiB` | `22.58 MiB` | `30.80 MiB` |
| 10× | `qemu_kvm_q35` | 1730.57 | `0.00 MiB` | `0.00 MiB` | `-8.98 MiB` |
| 10× | `qemu_kvm_microvm` | 1756.62 | `0.00 MiB` | `0.00 MiB` | `-1.73 MiB` |

## 5. Methodology, Fairness & Structural Differences

- **Hardware virtualization parity:** QEMU runs with `-enable-kvm -cpu host` (native VT-x/AMD-V), `-nodefaults -no-user-config -nic none`, and direct kernel+initramfs boot (no BIOS/GRUB/disk/DHCP/cloud-init delay).
- **Security boundary difference (crucial):** KVM/QEMU enforces a hardware-virtualized boundary with a **separate guest Linux kernel** (stronger against kernel exploits). Silo shares the host kernel via namespaces, OverlayFS, cgroups v2, dropped capabilities, `no_new_privs`, and seccomp-bpf (lighter and faster, narrower threat model).
- **Memory accounting:** Both `VmRSS` (includes shared RO mappings per process) and `Pss` (Proportional Set Size from `smaps_rollup`) plus host `MemAvailable` drop are reported. QEMU allocates guest RAM lazily in host pages as touched; minimal initrd guests typically touch far less than the `64 MiB` ceiling.
