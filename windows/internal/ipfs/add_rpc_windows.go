package ipfs

import "golang.org/x/sys/windows"

func hiddenFileAttribute(path string) bool {
	value, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	flags, err := windows.GetFileAttributes(value)
	return err == nil && flags&windows.FILE_ATTRIBUTE_HIDDEN != 0
}
