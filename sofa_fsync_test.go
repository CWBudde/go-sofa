package sofa

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
)

// TestSyncFile guards Save on Windows, where a file can only be flushed
// through a handle that was opened for writing.
func TestSyncFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.bin")
	if err := os.WriteFile(path, []byte("sofa"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := syncFile(path); err != nil {
		t.Fatalf("syncFile() error = %v", err)
	}
	if err := syncFile(filepath.Join(t.TempDir(), "missing")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("syncFile(missing) error = %v, want fs.ErrNotExist", err)
	}
}

// TestSyncDir checks that a directory sync either succeeds or fails only in
// the way Save tolerates.
func TestSyncDir(t *testing.T) {
	if err := syncDir(t.TempDir()); err != nil && !syncUnsupported(err) {
		t.Fatalf("syncDir() error = %v", err)
	}
}

func TestSyncUnsupported(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("every directory-sync error is tolerated on Windows")
	}
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"EINVAL", &fs.PathError{Op: "sync", Path: "/d", Err: syscall.EINVAL}, true},
		{"ENOTSUP", &fs.PathError{Op: "sync", Path: "/d", Err: syscall.ENOTSUP}, true},
		{"ErrUnsupported", errors.ErrUnsupported, true},
		{"EIO", &fs.PathError{Op: "sync", Path: "/d", Err: syscall.EIO}, false},
		{"permission", fs.ErrPermission, false},
	}
	for _, tt := range tests {
		if got := syncUnsupported(tt.err); got != tt.want {
			t.Errorf("syncUnsupported(%s) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
