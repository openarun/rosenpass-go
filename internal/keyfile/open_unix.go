//go:build unix

package keyfile

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func openWrite(path string, mode os.FileMode) (*os.File, error) {
	fd, err := unix.Open(path, unix.O_WRONLY|unix.O_CREAT|unix.O_TRUNC|unix.O_NOFOLLOW|unix.O_CLOEXEC, uint32(mode.Perm()))
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), path), nil
}

func checkSecretFileMode(path string) error {
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to load secret from symlink %q", path)
	}
	if st.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("refusing to load secret %q: mode %04o is group/world-accessible (want 0600)", path, st.Mode().Perm())
	}
	return nil
}
