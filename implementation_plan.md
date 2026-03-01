# Minimal Linux Container Sandbox in Go

## Overview

Build an ultra-minimal container sandbox in Go inspired by [Linux containers in 500 LOC](https://blog.lizzie.io/linux-containers-in-500-loc.html). The goal is to create a working sandbox that demonstrates the core concepts with as few lines as possible while still being functional and educational.

## Core Technologies

| Component | Purpose |
|-----------|---------|
| **Namespaces** | Isolate process view (PID, Mount, Network, UTS, IPC, User) |
| **Capabilities** | Fine-grained privilege dropping |
| **Cgroups** | Resource limits (memory, CPU, pids) |
| **Seccomp** | System call filtering |
| **Pivot Root** | Change root filesystem |

## Implementation Plan

### Phase 1: Basic Structure

1. **Command-line interface**
   - `-m` : mount directory (rootfs)
   - `-u` : UID to run as
   - `-c` : command to execute

2. **Namespace creation**
   - Use `clone()` with flags for: `CLONE_NEWNS`, `CLONE_NEWPID`, `CLONE_NEWIPC`, `CLONE_NEWNET`, `CLONE_NEWUTS`, `CLONE_NEWUSER`
   - Setup socket pair for parent-child communication

### Phase 2: Child Process Setup

3. **Hostname setting** (simple hash-based)

4. **Mount isolation**
   - Remount with `MS_PRIVATE`
   - Create temp directory
   - Bind mount user-specified directory
   - Pivot root
   - Unmount old root

5. **User namespace**
   - Write uid_map/gid_map via `/proc`
   - Switch to specified UID

### Phase 3: Security Restrictions

6. **Capability dropping**
   - Drop dangerous capabilities:
     - CAP_AUDIT_CONTROL, CAP_AUDIT_READ, CAP_AUDIT_WRITE
     - CAP_SYS_ADMIN, CAP_SYS_MODULE, CAP_SYS_RAWIO
     - CAP_NET_ADMIN, CAP_SYS_BOOT, CAP_SYS_TIME
     - CAP_MKNOD, CAP_SETFCAP, CAP_SYSLOG
     - And others

7. **Seccomp filtering**
   - Block dangerous syscalls:
     - `chmod`/`fchmod` with S_ISUID/S_ISGID
     - `unshare`/`clone` with CLONE_NEWUSER
     - `ioctl` with TIOCSTI
     - `keyctl`, `add_key`, `request_key`
     - `ptrace`, `userfaultfd`
     - `perf_event_open`
     - NUMA-related syscalls

### Phase 4: Resource Limits

8. **Cgroups setup**
   - Memory limit: 1GB
   - CPU shares: 256 (25% of system)
   - PIDs max: 64
   - Create cgroup hierarchy under `/sys/fs/cgroup`

9. **Rlimit**
   - File descriptor limit: 64

### Phase 5: Execution

10. **Execve**
    - Execute the specified command
    - Pass environment variables

## File Structure

```
go-sandbox/
├── cmd/
│   └── contained/
│       └── main.go       # Main entry point
├── pkg/
│   ├── namespace.go      # Namespace handling
│   ├── mount.go          # Mount/pivot root
│   ├── capability.go     # Capability dropping
│   ├── seccomp.go       # Syscall filtering
│   ├── cgroup.go        # Cgroup management
│   └── config.go        # Configuration struct
├── go.mod
└── README.md
```

## Key Differences from Original C Implementation

- Use Go's `syscall` package and `unix` package for syscalls
- Leverage Go's goroutines instead of manual process management
- Use `golang.org/x/sys` for better syscall wrappers
- Simplified error handling
- More idiomatic Go code while keeping it minimal

## Minimal Target

Target under 500 lines of Go code (excluding comments and blank lines) to match the spirit of the original.

## Requirements

- Linux kernel 4.7+ (for seccomp improvements)
- Root privileges (to create namespaces)
- Go 1.20+

## Usage Example

```bash
sudo ./contained -m ./rootfs -u 0 -c /bin/sh
```

This runs `/bin/sh` inside the sandbox with `./rootfs` as the root filesystem.
