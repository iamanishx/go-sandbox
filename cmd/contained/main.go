package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"syscall"

	"github.com/manish/gosandbox/pkg"
	"golang.org/x/sys/unix"
)

const stackSize = 1024 * 1024

var globalConfig *sandbox.Config

func setCloseOnExec(fd int) error {
	_, _, errno := unix.Syscall(unix.SYS_FCNTL, uintptr(fd), uintptr(unix.F_SETFD), unix.FD_CLOEXEC)
	if errno != 0 {
		return errno
	}
	return nil
}

func main() {
	mountDir := flag.String("m", "", "mount directory (rootfs)")
	uid := flag.Int("u", 0, "uid to run as")
	flag.Parse()

	if *mountDir == "" || flag.NArg() == 0 {
		fmt.Fprintf(os.Stderr, "Usage: %s -m <mountdir> -u <uid> <cmd> [args...]\n", os.Args[0])
		os.Exit(1)
	}

	hostname := sandbox.ChooseHostname()
	config := &sandbox.Config{
		UID:      *uid,
		Hostname: hostname,
		MountDir: *mountDir,
		Args:     flag.Args(),
	}

	if err := setupCgroups(config); err != nil {
		log.Printf("cgroups: %v\n", err)
		cleanup(config)
		os.Exit(1)
	}

	if err := runContainer(config); err != nil {
		log.Printf("container: %v\n", err)
		cleanup(config)
		os.Exit(1)
	}

	cleanup(config)
}

func setupCgroups(config *sandbox.Config) error {
	dir := filepath.Join("/sys/fs/cgroup", config.Hostname)
	if err := os.MkdirAll(dir, 0755); err != nil && !os.IsExist(err) {
		return fmt.Errorf("mkdir %s: %v", dir, err)
	}

	settings := map[string]string{
		"memory.max": "1073741824",
		"pids.max":   "64",
		"cpu.max":    "100000 100000",
	}

	for name, value := range settings {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(value), 0644); err != nil {
			return fmt.Errorf("write %s: %v", path, err)
		}
	}

	if err := os.WriteFile(filepath.Join(dir, "cgroup.procs"), []byte("0"), 0644); err != nil {
		return fmt.Errorf("write cgroup.procs: %v", err)
	}

	return nil
}

func cleanup(config *sandbox.Config) {
	dir := filepath.Join("/sys/fs/cgroup", config.Hostname)
	os.RemoveAll(dir)
}

func runContainer(config *sandbox.Config) error {
	sockets, err := unix.Socketpair(unix.AF_LOCAL, unix.SOCK_SEQPACKET, 0)
	if err != nil {
		return fmt.Errorf("socketpair: %v", err)
	}

	if err := setCloseOnExec(sockets[0]); err != nil {
		unix.Close(sockets[0])
		unix.Close(sockets[1])
		return fmt.Errorf("fcntl: %v", err)
	}

	config.Fd = sockets[1]
	globalConfig = config

	stack := make([]byte, stackSize)

	flags := unix.CLONE_NEWNS |
		unix.CLONE_NEWCGROUP |
		unix.CLONE_NEWPID |
		unix.CLONE_NEWIPC |
		unix.CLONE_NEWNET |
		unix.CLONE_NEWUTS |
		int(unix.SIGCHLD)

	childPid, err := sandbox.Clone(childFunc, stack, flags)
	if err != nil {
		unix.Close(sockets[0])
		unix.Close(sockets[1])
		return fmt.Errorf("clone: %v", err)
	}

	unix.Close(sockets[1])
	config.Fd = 0

	if err := sandbox.SetupUserNamespace(childPid, sockets[0]); err != nil {
		unix.Close(sockets[0])
		return fmt.Errorf("setup user ns: %v", err)
	}

	unix.Close(sockets[0])

	var status unix.WaitStatus
	_, err = unix.Wait4(childPid, &status, 0, nil)
	if err != nil {
		return fmt.Errorf("wait4: %v", err)
	}

	if !status.Exited() {
		return fmt.Errorf("child exited abnormally")
	}

	return nil
}

func childFunc() int {
	config := globalConfig

	fmt.Fprintf(os.Stderr, "child: start\n")

	if err := unix.Sethostname([]byte(config.Hostname)); err != nil {
		fmt.Fprintf(os.Stderr, "child: sethostname: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "child: hostname done\n")

	fmt.Fprintf(os.Stderr, "child: setup mounts\n")
	if err := sandbox.SetupMounts(config); err != nil {
		fmt.Fprintf(os.Stderr, "child: mounts: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "child: mounts done\n")

	fmt.Fprintf(os.Stderr, "child: user ns\n")
	_, err := sandbox.HandleChildUserNamespace(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "child: user ns: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "child: user ns done\n")

	fmt.Fprintf(os.Stderr, "child: switch uid\n")
	if err := sandbox.SwitchToUid(config.UID); err != nil {
		fmt.Fprintf(os.Stderr, "child: switch uid: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "child: uid done\n")

	fmt.Fprintf(os.Stderr, "child: drop caps\n")
	if err := sandbox.DropCapabilities(); err != nil {
		fmt.Fprintf(os.Stderr, "child: drop caps: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "child: caps done\n")

	fmt.Fprintf(os.Stderr, "child: exec\n")
	if err := syscall.Exec(config.Args[0], config.Args, nil); err != nil {
		fmt.Fprintf(os.Stderr, "child: exec: %v\n", err)
		return 1
	}

	return 0
}
