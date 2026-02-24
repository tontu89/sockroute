package watcher

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestWatcher_DetectsFileChange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ips.txt")
	os.WriteFile(path, []byte("10.0.0.1\n"), 0644)

	var callCount atomic.Int32

	w, err := New([]string{path}, func(changedPath string) {
		callCount.Add(1)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	go w.Run()

	// Wait for watcher to settle
	time.Sleep(200 * time.Millisecond)

	// Modify the file
	os.WriteFile(path, []byte("10.0.0.1\n10.0.0.2\n"), 0644)

	// Wait for callback
	deadline := time.After(3 * time.Second)
	for {
		if callCount.Load() > 0 {
			break
		}
		select {
		case <-deadline:
			t.Fatal("timeout waiting for file change callback")
		default:
			time.Sleep(50 * time.Millisecond)
		}
	}
}

func TestWatcher_MultipleFiles(t *testing.T) {
	dir := t.TempDir()
	path1 := filepath.Join(dir, "a.txt")
	path2 := filepath.Join(dir, "b.txt")
	os.WriteFile(path1, []byte("1\n"), 0644)
	os.WriteFile(path2, []byte("2\n"), 0644)

	var changedFiles []string
	w, err := New([]string{path1, path2}, func(changedPath string) {
		changedFiles = append(changedFiles, changedPath)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	go w.Run()
	time.Sleep(200 * time.Millisecond)

	os.WriteFile(path2, []byte("2-updated\n"), 0644)

	deadline := time.After(3 * time.Second)
	for {
		if len(changedFiles) > 0 {
			break
		}
		select {
		case <-deadline:
			t.Fatal("timeout waiting for file change callback")
		default:
			time.Sleep(50 * time.Millisecond)
		}
	}
}
