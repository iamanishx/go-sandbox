package sandbox

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func SetupMounts(config *Config) error {
	if err := unix.Mount("", "/", "", unix.MS_REC|unix.MS_PRIVATE, ""); err != nil {
		return fmt.Errorf("remount private: %v", err)
	}

	tmpDir, err := os.MkdirTemp("", "sandbox-")
	if err != nil {
		return fmt.Errorf("mkdtemp: %v", err)
	}

	if err := unix.Mount(config.MountDir, tmpDir, "", unix.MS_BIND|unix.MS_PRIVATE, ""); err != nil {
		return fmt.Errorf("bind mount: %v", err)
	}

	oldRootDir, err := os.MkdirTemp(tmpDir, "oldroot-")
	if err != nil {
		return fmt.Errorf("mkdtemp oldroot: %v", err)
	}

	if err := unix.PivotRoot(tmpDir, oldRootDir); err != nil {
		return fmt.Errorf("pivot_root: %v", err)
	}

	if err := unix.Chdir("/"); err != nil {
		return fmt.Errorf("chdir /: %v", err)
	}

	oldRoot := filepath.Base(oldRootDir)
	if err := unix.Unmount("/"+oldRoot, unix.MNT_DETACH); err != nil {
		return fmt.Errorf("unmount oldroot: %v", err)
	}

	if err := unix.Rmdir("/" + oldRoot); err != nil {
		return fmt.Errorf("rmdir oldroot: %v", err)
	}

	return nil
}
