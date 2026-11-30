//go:build windows

package engine

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// Windows puede dar la misma carpeta con su nombre corto 8.3 (RUNNER~1) o el
// largo (runneradmin): git worktree list devuelve uno y TEMP el otro.
func TestSameDirShortAndLongName(t *testing.T) {
	long := filepath.Join(t.TempDir(), "una carpeta larga")
	if err := os.Mkdir(long, 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := syscall.UTF16PtrFromString(long)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]uint16, 1024)
	n, err := syscall.GetShortPathName(p, &buf[0], uint32(len(buf)))
	if err != nil || n == 0 {
		t.Skipf("sin nombre corto: %v", err)
	}
	short := syscall.UTF16ToString(buf[:n])
	if strings.EqualFold(short, long) {
		t.Skip("el volumen no genera nombres 8.3")
	}
	if !sameDir(short, long) {
		t.Errorf("sameDir(%q, %q) = false; es la misma carpeta", short, long)
	}
	if sameDir(short, filepath.Dir(long)) {
		t.Error("sameDir confunde una carpeta con su padre")
	}
}
