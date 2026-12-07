package jobs

import "syscall"

// SystemDiskFree is the space available to unprivileged users.
func SystemDiskFree(path string) (int64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, err
	}
	return availableBytes(&st), nil
}

// Block counts are in units of Frsize. Bsize is only the preferred I/O size
// and can be larger: virtiofs reports 1 MiB against 4 KiB fragments.
func availableBytes(st *syscall.Statfs_t) int64 {
	unit := int64(st.Frsize)
	if unit == 0 {
		unit = int64(st.Bsize)
	}
	return int64(st.Bavail) * unit
}
