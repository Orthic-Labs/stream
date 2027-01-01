package streamserver

import "golang.org/x/sys/windows"

// availableSpace is the bytes this user may still write in the volume holding dir.
func availableSpace(dir string) (uint64, error) {
	p, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return 0, err
	}
	var available uint64
	err = windows.GetDiskFreeSpaceEx(p, &available, nil, nil)
	return available, err
}
