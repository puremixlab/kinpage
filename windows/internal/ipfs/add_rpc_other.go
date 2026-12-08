//go:build !windows

package ipfs

func hiddenFileAttribute(string) bool { return false }
