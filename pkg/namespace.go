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

	r1, _, err = syscall.Syscall6(
		56,
		uintptr(flags),
		uintptr(len(stack)),
		0, 0, 0, 0,
	)

	if err != 0 {
		return -1, err
	}

	if r1 == 0 {
		fn()
		os.Exit(0)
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
	if err != nil && n == 0 {
		return false, fmt.Errorf("read from parent: %v", err)
	}

	return hasUserNs, nil
}

func SetupUserNamespace(childPid int, hasUserNs bool, fd int) error {
	if !hasUserNs {
		var result int = 0
		unix.Write(fd, []byte(fmt.Sprintf("%d", result)))
		return nil
	}

	offset := 10000
	count := 2000

	for _, f := range []string{"uid_map", "gid_map"} {
		path := fmt.Sprintf("/proc/%d/%s", childPid, f)
		ofd, err := unix.Open(path, unix.O_WRONLY, 0)
		if err != nil {
			var result int = 1
			unix.Write(fd, []byte(fmt.Sprintf("%d", result)))
			return nil
		}
		_, err = unix.Write(ofd, []byte(fmt.Sprintf("0 %d %d\n", offset, count)))
		unix.Close(ofd)
		if err != nil {
			var result int = 1
			unix.Write(fd, []byte(fmt.Sprintf("%d", result)))
			return nil
		}
	}

	var buf [4]byte
	if _, err := unix.Read(fd, buf[:]); err != nil {
		return fmt.Errorf("read from child: %v", err)
	}
	return nil
}

func SwitchToUid(uid int) error {
	if err := unix.Setgroups([]int{uid}); err != nil {
		return fmt.Errorf("setgroups: %v", err)
	}
	if err := unix.Setresgid(uid, uid, uid); err != nil {
		return fmt.Errorf("setresgid: %v", err)
	}
	if err := unix.Setresuid(uid, uid, uid); err != nil {
		return fmt.Errorf("setresuid: %v", err)
	}
	return nil
}
