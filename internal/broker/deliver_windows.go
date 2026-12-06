//go:build windows

package broker

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Delivering the pre-shared key to wg.exe without leaving it on disk.
//
// What wg.exe accepts: wireguard-tools reads the key of `preshared-key
// <path>` with fopen(path, "r") (config.c, parse_keyfile) and has no special
// case for stdin, so "/dev/stdin" and "-" do not work on Windows, and an
// anonymous pipe or an inherited handle cannot be named on the command line.
// What fopen() does accept is anything CreateFile can open, including a named
// pipe. So the key is served from a named pipe created for this one call:
//
//   - random 128 bit name, so it cannot be guessed;
//   - one instance only (FILE_FLAG_FIRST_PIPE_INSTANCE, max instances 1), so
//     no other process can squat on the name before wg.exe connects;
//   - outbound byte mode, remote clients rejected;
//   - a protected DACL that grants access to the current user only;
//   - the key is written once, when the first client connects, and the pipe
//     is gone right after. Pipe data lives in non-paged kernel memory.
//
// If the pipe cannot be created, or wg.exe fails without ever having opened it
// (a wg.exe that cannot read pipes), startWGTempFile is used as a fallback.
//
// Residual risk:
//   - Pipe path: the key is readable by every process of the same user that
//     wins the race to connect first, and by administrators/SYSTEM. This is
//     the same exposure as the command line of the Unix variant (which is
//     visible to the same set of principals) and as wg's own memory.
//   - Fallback path: the key is in a file in %TEMP% (CreateTemp, mode 0600,
//     which does not translate to an ACL on Windows; the file inherits the
//     ACL of the user's temp directory) for as long as wg.exe runs. It is
//     overwritten with zeros and deleted afterwards, also when starting wg
//     fails, but this is best effort only: it cannot defeat journaling, NTFS
//     snapshots, or SSD wear levelling, and a crash of rosenpass during the
//     call leaves the file behind.
//   - This code has been compiled for Windows but not run on a Windows host.

// startWG runs wg.exe; see the comment above for how the key reaches it.
func startWG(command string, build func(keyArg string) []string, key []byte) (func() error, error) {
	srv, err := newPipeServer(key)
	if err != nil {
		slog.Warn("could not create a named pipe for the psk; falling back to a temporary file", "err", err)
		return startWGTempFile(command, build, key)
	}

	cmd := exec.Command(command, build(srv.path)...)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		srv.finish()
		return nil, mapStartErr(err)
	}
	return func() error {
		err := cmd.Wait()
		served := srv.finish()
		if err != nil && !served {
			slog.Warn("wg.exe did not read the psk from the named pipe; retrying with a temporary file", "err", err)
			wait, err := startWGTempFile(command, build, key)
			if err != nil {
				return err
			}
			return wait()
		}
		return err
	}, nil
}

// startWGTempFile passes the key in a temporary file, which is wiped and
// removed once wg.exe finished or could not be started.
func startWGTempFile(command string, build func(keyArg string) []string, key []byte) (func() error, error) {
	name, cleanup, err := writeTempKeyFile(key)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(command, build(name)...)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		cleanup()
		return nil, mapStartErr(err)
	}
	return func() error {
		defer cleanup()
		return cmd.Wait()
	}, nil
}

// pipeServer serves one key over a named pipe, in a goroutine.
type pipeServer struct {
	path    string
	handle  windows.Handle
	done    chan struct{}
	served  atomic.Bool // a client connected and got the key
	aborted atomic.Bool // finish was called before a client got the key
}

func newPipeServer(key []byte) (*pipeServer, error) {
	var rnd [16]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return nil, err
	}
	path := `\\.\pipe\rosenpass-psk-` + hex.EncodeToString(rnd[:])
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}

	// Allow the current user only (protected DACL, no inheritance).
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return nil, err
	}
	sa := &windows.SecurityAttributes{
		Length:             uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
		SecurityDescriptor: sd,
	}

	h, err := windows.CreateNamedPipe(name,
		windows.PIPE_ACCESS_OUTBOUND|windows.FILE_FLAG_FIRST_PIPE_INSTANCE,
		windows.PIPE_TYPE_BYTE|windows.PIPE_READMODE_BYTE|windows.PIPE_WAIT|windows.PIPE_REJECT_REMOTE_CLIENTS,
		1, uint32(len(key)), 0, 0, sa)
	if err != nil {
		return nil, err
	}

	s := &pipeServer{path: path, handle: h, done: make(chan struct{})}
	go s.serve(key)
	return s, nil
}

func (s *pipeServer) serve(key []byte) {
	defer close(s.done)
	defer windows.CloseHandle(s.handle)

	if err := windows.ConnectNamedPipe(s.handle, nil); err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
		return
	}
	if s.aborted.Load() {
		return // woken up by finish, not by wg.exe
	}

	if _, err := writeAll(s.handle, key); err != nil {
		slog.Error("could not write psk to the named pipe", "err", err)
		return
	}
	// Only mark served after a full write so finish() can fall back to a
	// temporary file when the client connected but never got the key.
	s.served.Store(true)
	// Returns once the client has read everything.
	_ = windows.FlushFileBuffers(s.handle)
	_ = windows.DisconnectNamedPipe(s.handle)
}

func writeAll(h windows.Handle, b []byte) (int, error) {
	total := 0
	for total < len(b) {
		var n uint32
		if err := windows.WriteFile(h, b[total:], &n, nil); err != nil {
			return total, err
		}
		total += int(n)
	}
	return total, nil
}

// finish shuts the server down, waits for it and reports whether a client
// (wg.exe) got the key. It may be called when wg.exe never connected.
func (s *pipeServer) finish() (served bool) {
	s.aborted.Store(true)
	if !s.served.Load() {
		// Unblock ConnectNamedPipe by connecting ourselves. Fails harmlessly
		// when the server is gone or busy already.
		if p, err := windows.UTF16PtrFromString(s.path); err == nil {
			if h, err := windows.CreateFile(p, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, 0, 0); err == nil {
				windows.CloseHandle(h)
			}
		}
	}
	<-s.done
	return s.served.Load()
}
