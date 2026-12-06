package broker

import (
	"os"
	"testing"
)

func TestWriteTempKeyFileAndCleanup(t *testing.T) {
	key := []byte("0123456789012345678901234567890123456789abcd")
	name, cleanup, err := writeTempKeyFile(key)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(name)
	if err != nil || string(got) != string(key) {
		t.Fatalf("file content %q, err %v", got, err)
	}
	if st, err := os.Stat(name); err != nil || st.Mode().Perm()&0o077 != 0 && !isWindows() {
		t.Fatalf("temp key file mode %v, err %v", st.Mode(), err)
	}
	cleanup()
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		t.Fatalf("temp key file still exists: %v", err)
	}
	cleanup() // must be safe to call twice
}

func TestWipeAndRemoveMissingFile(t *testing.T) {
	wipeAndRemove(t.TempDir()+"/does-not-exist", 44) // must not panic
}

func isWindows() bool { return os.PathSeparator == '\\' }
