package sandbox

import (
	"fmt"

	"golang.org/x/sys/unix"
)

const (
	CAP_AUDIT_CONTROL   = 30
	CAP_AUDIT_READ      = 31
	CAP_AUDIT_WRITE     = 29
	CAP_BLOCK_SUSPEND   = 36
	CAP_DAC_READ_SEARCH = 28
	CAP_FSETID          = 43
	CAP_IPC_LOCK        = 14
	CAP_MAC_ADMIN       = 32
	CAP_MAC_OVERRIDE    = 33
	CAP_MKNOD           = 27
	CAP_SETFCAP         = 31
	CAP_SYSLOG          = 34
	CAP_SYS_ADMIN       = 21
	CAP_SYS_BOOT        = 22
	CAP_SYS_MODULE      = 16
	CAP_SYS_NICE        = 23
	CAP_SYS_RAWIO       = 17
	CAP_SYS_RESOURCE    = 24
	CAP_SYS_TIME        = 25
	CAP_WAKE_ALARM      = 35
)

func DropCapabilities() error {
	dropCaps := []int{
		CAP_AUDIT_CONTROL,
		CAP_AUDIT_READ,
		CAP_AUDIT_WRITE,
		CAP_BLOCK_SUSPEND,
		CAP_DAC_READ_SEARCH,
		CAP_FSETID,
		CAP_IPC_LOCK,
		CAP_MAC_ADMIN,
		CAP_MAC_OVERRIDE,
		CAP_MKNOD,
		CAP_SETFCAP,
		CAP_SYSLOG,
		CAP_SYS_ADMIN,
		CAP_SYS_BOOT,
		CAP_SYS_MODULE,
		CAP_SYS_NICE,
		CAP_SYS_RAWIO,
		CAP_SYS_RESOURCE,
		CAP_SYS_TIME,
		CAP_WAKE_ALARM,
	}

	for _, cap := range dropCaps {
		if err := unix.Prctl(23, uintptr(cap), 0, 0, 0); err != nil {
			return fmt.Errorf("prctl drop cap %d: %v", cap, err)
		}
	}

	if err := unix.Prctl(38, 1, 0, 0, 0); err != nil {
		return fmt.Errorf("prctl no new privs: %v", err)
	}

	return nil
}
