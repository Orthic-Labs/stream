package streamserver

import "golang.org/x/sys/unix"

// availableSpace is the bytes this user may still write in the volume holding dir.
func availableSpace(dir string) (uint64, error) {
	var s unix.Statfs_t
	if err := unix.Statfs(dir, &s); err != nil {
		return 0, err
	}
	return uint64(s.Bavail) * uint64(s.Frsize), nil
}
