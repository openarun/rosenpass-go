//go:build windows

package keyfile

import "os"

func openWrite(path string, mode os.FileMode) (*os.File, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
}

func checkSecretFileMode(path string) error {
	// Windows ACLs are not expressed as Unix permission bits.
	return nil
}
