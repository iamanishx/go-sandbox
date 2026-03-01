package sandbox

import (
	"fmt"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func Clone(fn func() int, stack []byte, flags int) (int, error) {
	var r1 uintptr
	var err syscall.Errno

	_ = stack

	r1, _, err = syscall.Syscall6(
		unix.SYS_CLONE,
		uintptr(flags),
		0,
		0,
		0,
		0,
		0,
	)

	if err != 0 {
		return -1, err
	}

	if r1 == 0 {
		exitCode := fn()
		os.Exit(exitCode)
	}

	return int(r1), nil
}

func HandleChildUserNamespace(config *Config) (bool, error) {
	hasUserNs := false
	if err := unix.Unshare(unix.CLONE_NEWUSER); err == nil {
		hasUserNs = true
	}

	var buf [1]byte
	if hasUserNs {
		buf[0] = 1
	}
	if _, err := unix.Write(config.Fd, buf[:]); err != nil {
		return false, fmt.Errorf("write to parent: %v", err)
	}

	var resultBuf [4]byte
	n, err := unix.Read(config.Fd, resultBuf[:])
	if err != nil {
		return false, fmt.Errorf("read from parent: %v", err)
	}
	if n == 0 {
		return false, fmt.Errorf("read from parent: unexpected EOF")
	}
	if resultBuf[0] != 0 {
		return false, fmt.Errorf("parent failed user namespace setup")
	}

	return hasUserNs, nil
}

func SetupUserNamespace(childPid int, fd int) error {
	var hasUserNs [1]byte
	n, err := unix.Read(fd, hasUserNs[:])
	if err != nil {
		return fmt.Errorf("read from child: %v", err)
	}
	if n != 1 {
		return fmt.Errorf("read from child: expected 1 byte, got %d", n)
	}

	if hasUserNs[0] == 0 {
		if _, err := unix.Write(fd, []byte{0, 0, 0, 0}); err != nil {
			return fmt.Errorf("write to child: %v", err)
		}
		return nil
	}

	offset := 10000
	count := 2000

	setGroupsPath := fmt.Sprintf("/proc/%d/setgroups", childPid)
	if err := os.WriteFile(setGroupsPath, []byte("deny"), 0644); err != nil && !os.IsNotExist(err) {
		unix.Write(fd, []byte{1, 0, 0, 0})
		return fmt.Errorf("write %s: %v", setGroupsPath, err)
	}

	for _, f := range []string{"uid_map", "gid_map"} {
		path := fmt.Sprintf("/proc/%d/%s", childPid, f)
		ofd, err := unix.Open(path, unix.O_WRONLY, 0)
		if err != nil {
			unix.Write(fd, []byte{1, 0, 0, 0})
			return fmt.Errorf("open %s: %v", path, err)
		}
		_, err = unix.Write(ofd, []byte(fmt.Sprintf("0 %d %d\n", offset, count)))
		unix.Close(ofd)
		if err != nil {
			unix.Write(fd, []byte{1, 0, 0, 0})
			return fmt.Errorf("write %s: %v", path, err)
		}
	}

	if _, err := unix.Write(fd, []byte{0, 0, 0, 0}); err != nil {
		return fmt.Errorf("write to child: %v", err)
	}

	return nil
}

func SwitchToUid(uid int) error {
	if uid == 0 {
		return nil
	}

	if unix.Geteuid() == uid && unix.Getegid() == uid {
		return nil
	}
	if err := unix.Setresgid(uid, uid, uid); err != nil {
		return fmt.Errorf("setresgid: %v", err)
	}
	if err := unix.Setresuid(uid, uid, uid); err != nil {
		return fmt.Errorf("setresuid: %v", err)
	}
	return nil
}
