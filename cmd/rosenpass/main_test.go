package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"rosenpass-go/internal/config"
)

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func runCLI(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errb bytes.Buffer
	err = run(context.Background(), args, &out, &errb)
	return out.String(), errb.String(), err
}

func freeUDPPort(t *testing.T) int {
	t.Helper()
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).Port
}

func TestGenKeys(t *testing.T) {
	dir := t.TempDir()
	pk, sk := filepath.Join(dir, "pk"), filepath.Join(dir, "sk")

	if _, _, err := runCLI(t, "gen-keys", "--public-key", pk, "--secret-key", sk); err != nil {
		t.Fatal(err)
	}
	pkSt, _ := os.Stat(pk)
	skSt, _ := os.Stat(sk)
	if pkSt.Size() != 524160 || skSt.Size() != 13568 {
		t.Fatalf("sizes pk=%d sk=%d", pkSt.Size(), skSt.Size())
	}
	if runtime.GOOS != "windows" && skSt.Mode().Perm() != 0o600 {
		t.Errorf("secret key mode %o", skSt.Mode().Perm())
	}
	if runtime.GOOS != "windows" && pkSt.Mode().Perm()&0o044 != 0o044 && pkSt.Mode().Perm()&0o600 != 0o600 {
		t.Errorf("public key mode %o", pkSt.Mode().Perm())
	}

	// Refuses to overwrite without --force.
	before, _ := os.ReadFile(sk)
	_, _, err := runCLI(t, "gen-keys", "-p", pk, "-s", sk)
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") ||
		!strings.Contains(err.Error(), "public-key file") || !strings.Contains(err.Error(), "secret-key file") {
		t.Fatalf("err = %v", err)
	}
	if after, _ := os.ReadFile(sk); !bytes.Equal(before, after) {
		t.Fatal("secret key overwritten without --force")
	}
	if _, _, err := runCLI(t, "gen-keys", "-p", pk, "-s", sk, "--force"); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(sk); bytes.Equal(before, after) {
		t.Fatal("--force did not regenerate the key")
	}

	// Missing arguments.
	if _, _, err := runCLI(t, "gen-keys", "-p", pk); err == nil || !strings.Contains(err.Error(), "either a config-file or both") {
		t.Fatalf("err = %v", err)
	}
}

func TestGenKeysFromConfig(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "c.toml")
	pk, sk := filepath.Join(dir, "pk"), filepath.Join(dir, "sk")
	os.WriteFile(cfg, []byte(fmt.Sprintf("public_key = %q\nsecret_key = %q\nlisten = []\npeers = []\n", pk, sk)), 0o600)
	if _, _, err := runCLI(t, "gen-keys", cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(sk); err != nil {
		t.Fatal(err)
	}
	if _, _, err := runCLI(t, "gen-keys", filepath.Join(dir, "missing.toml")); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("err = %v", err)
	}
}

func TestGenConfigAndValidate(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "c.toml")
	if _, _, err := runCLI(t, "gen-config", cfg); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(cfg)
	if string(got) != config.ExampleConfig {
		t.Fatal("gen-config did not write the example config")
	}
	if _, _, err := runCLI(t, "gen-config", cfg); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("err = %v", err)
	}
	os.WriteFile(cfg, []byte("junk"), 0o600)
	if _, _, err := runCLI(t, "gen-config", "-f", cfg); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(cfg); string(got) != config.ExampleConfig {
		t.Fatal("--force did not overwrite")
	}

	// The example parses, but the key files do not exist.
	_, stderr, err := runCLI(t, "validate", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr, "is valid TOML and conforms to the expected schema") ||
		!strings.Contains(stderr, "contains logical errors") || !strings.Contains(stderr, "could not find public-key file") {
		t.Fatalf("stderr = %q", stderr)
	}

	bad := filepath.Join(dir, "bad.toml")
	os.WriteFile(bad, []byte("listen = []\npeers = []\nbogus = 1\n"), 0o600)
	_, stderr, err = runCLI(t, "validate", bad)
	if err != nil || !strings.Contains(stderr, "is not valid") {
		t.Fatalf("stderr = %q, err = %v", stderr, err)
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"-v", "-q", "gen-config", "x"},
		{"--log-level", "loud", "gen-config", "x"},
		{"bogus-command"},
		{"gen-config"},
		{"exchange"},
		{"exchange-config"},
		{"gen-keys", "--nope"},
	} {
		_, _, err := runCLI(t, args...)
		var ue *usageError
		if !errors.As(err, &ue) {
			t.Errorf("run(%q) err = %v, want usage error", args, err)
		}
	}
	for _, args := range [][]string{{"--help"}, {"gen-keys", "--help"}, {"exchange", "-h"}} {
		out, _, err := runCLI(t, args...)
		if !errors.Is(err, errHelp) || !strings.Contains(out, "Usage:") {
			t.Errorf("run(%q): out=%q err=%v", args, out, err)
		}
	}
}

func TestExchangeBadConfig(t *testing.T) {
	dir := t.TempDir()
	// Valid TOML, but no key files.
	cfg := filepath.Join(dir, "c.toml")
	os.WriteFile(cfg, []byte("public_key = '/nope/pk'\nsecret_key = '/nope/sk'\nlisten = []\npeers = []\n"), 0o600)
	if _, _, err := runCLI(t, "exchange-config", cfg); err == nil || !strings.Contains(err.Error(), "could not find public-key file") {
		t.Fatalf("err = %v", err)
	}
	if _, _, err := runCLI(t, "exchange-config", filepath.Join(dir, "missing")); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("err = %v", err)
	}
}

// TestExchangeEndToEnd generates two key pairs, configures one side with
// `exchange` tokens (storing the config with -c) and the other with a TOML
// file for `exchange-config`, and lets them exchange keys over localhost.
func TestExchangeEndToEnd(t *testing.T) {
	for _, version := range []string{"V02", "V03"} {
		t.Run(version, func(t *testing.T) {
			dir := t.TempDir()
			pkA, skA := filepath.Join(dir, "a.pk"), filepath.Join(dir, "a.sk")
			pkB, skB := filepath.Join(dir, "b.pk"), filepath.Join(dir, "b.sk")
			outA, outB := filepath.Join(dir, "a.out"), filepath.Join(dir, "b.out")
			for _, k := range [][2]string{{pkA, skA}, {pkB, skB}} {
				if _, _, err := runCLI(t, "gen-keys", "-p", k[0], "-s", k[1]); err != nil {
					t.Fatal(err)
				}
			}
			portA, portB := freeUDPPort(t), freeUDPPort(t)

			// B: config file, responder only.
			cfgB := filepath.Join(dir, "b.toml")
			os.WriteFile(cfgB, []byte(fmt.Sprintf(`public_key = %q
secret_key = %q
listen = ["127.0.0.1:%d"]
verbosity = "Verbose"

[[peers]]
public_key = %q
key_out = %q
protocol_version = %q
`, pkB, skB, portB, pkA, outB, version)), 0o600)

			// A: token grammar (V02) or the same config from a file (V03);
			// initiates towards B.
			cfgA := filepath.Join(dir, "a.toml")
			argsA := []string{"exchange", "public-key", pkA, "secret-key", skA, "listen", fmt.Sprintf("127.0.0.1:%d", portA),
				"peer", "public-key", pkB, "endpoint", fmt.Sprintf("127.0.0.1:%d", portB), "outfile", outA, "-c", cfgA}

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			outBufA, outBufB := &syncBuffer{}, &syncBuffer{}
			var wg sync.WaitGroup
			errs := make(chan error, 2)
			wg.Add(2)
			go func() {
				defer wg.Done()
				errs <- run(ctx, []string{"exchange-config", cfgB}, outBufB, os.Stderr)
			}()
			time.Sleep(200 * time.Millisecond)

			if version == "V03" {
				// The token grammar has no protocol version: take the config
				// the tokens describe, switch it to V03 and run it from a file.
				cfg, err := config.ParseArgs(argsA[1:len(argsA)-2], nil)
				if err != nil {
					t.Fatal(err)
				}
				cfg.Peers[0].ProtocolVersion = config.V03
				if err := cfg.Store(cfgA); err != nil {
					t.Fatal(err)
				}
				argsA = []string{"exchange-config", cfgA}
			}
			go func() {
				defer wg.Done()
				errs <- run(ctx, argsA, outBufA, os.Stderr)
			}()

			deadline := time.Now().Add(30 * time.Second)
			var ka, kb []byte
			for time.Now().Before(deadline) {
				ka, _ = os.ReadFile(outA)
				kb, _ = os.ReadFile(outB)
				if len(ka) > 0 && bytes.Equal(ka, kb) {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			if len(ka) == 0 || !bytes.Equal(ka, kb) {
				t.Fatalf("keys do not match: %q vs %q", ka, kb)
			}
			if raw, err := base64.StdEncoding.DecodeString(string(ka)); err != nil || len(raw) != 32 {
				t.Fatalf("key %q is not base64 of 32 bytes", ka)
			}
			for _, c := range []struct {
				buf  *syncBuffer
				file string
			}{{outBufA, outA}, {outBufB, outB}} {
				// The line is printed right after the file is written.
				wantSuffix := fmt.Sprintf(" key-file %q exchanged\n", c.file)
				for i := 0; i < 100 && !strings.HasSuffix(c.buf.String(), wantSuffix); i++ {
					time.Sleep(20 * time.Millisecond)
				}
				line := c.buf.String()
				if !strings.HasPrefix(line, "output-key peer ") || !strings.HasSuffix(line, wantSuffix) {
					t.Errorf("stdout line = %q", line)
				}
			}

			cancel()
			wg.Wait()
			close(errs)
			for err := range errs {
				if err != nil {
					t.Errorf("run: %v", err)
				}
			}
		})
	}
}
