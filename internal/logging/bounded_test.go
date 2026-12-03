package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func openTestLog(t *testing.T, path string, limit int64) *boundedLog {
	t.Helper()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return &boundedLog{file: f, limit: limit}
}

func TestRotateExistingOversizedLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my-vm.log")
	if err := os.WriteFile(path, []byte("oldest1234"), 0600); err != nil {
		t.Fatal(err)
	}
	w := openTestLog(t, path, 4)
	check := func(write, previous, current string) {
		t.Helper()
		if n, err := w.Write([]byte(write)); err != nil || n != len(write) {
			t.Fatalf("write %d bytes: %v", n, err)
		}
		for name, want := range map[string]string{path: current, path + ".1": previous} {
			if got, err := os.ReadFile(name); err != nil || string(got) != want {
				t.Fatalf("read %s: %q, %v", name, got, err)
			}
		}
	}
	check("a", "1234", "a")
	check("bcd", "1234", "abcd")
	check("abcdefghij", "efgh", "ij")
}

func TestConcurrentRotationWithSeparateHandles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my-vm.log")
	var workers sync.WaitGroup
	for i := range 4 {
		w := openTestLog(t, path, 80)
		workers.Go(func() {
			for j := range 5 {
				if _, err := fmt.Fprintf(w, "%03d:%03d\n", i, j); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	workers.Wait()
	var records string
	for _, name := range []string{path + ".1", path} {
		data, err := os.ReadFile(name)
		if err != nil || len(data) != 80 {
			t.Fatalf("read %s: %d bytes, %v", name, len(data), err)
		}
		records += string(data)
	}
	for i := range 4 {
		for j := range 5 {
			record := fmt.Sprintf("%03d:%03d\n", i, j)
			if strings.Count(records, record) != 1 {
				t.Errorf("expected one copy of %q", record)
			}
		}
	}
}
