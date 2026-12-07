package code

import (
	"os"
	"path/filepath"
	"testing"
)

func createFile(t *testing.T, path string, size int) {
	t.Helper()

	data := make([]byte, size)
	err := os.WriteFile(path, data, 0600)
	if err != nil {
		t.Fatalf("failed to create file: %v", err)
	}
}

func TestGetPathSize(t *testing.T) {
	t.Run("single file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.txt")
		createFile(t, path, 100)

		got, err := GetPathSize(path, false, false, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got != "100B" {
			t.Errorf("expected 100B, got %s", got)
		}
	})

	t.Run("directory without recursion", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, filepath.Join(dir, "file.txt"), 100)

		nestedDir := filepath.Join(dir, "nested")
		if err := os.Mkdir(nestedDir, 0750); err != nil {
			t.Fatal(err)
		}
		createFile(t, filepath.Join(nestedDir, "nested.txt"), 200)

		got, err := GetPathSize(dir, false, false, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got != "100B" {
			t.Errorf("expected 100B, got %s", got)
		}
	})

	t.Run("recursive directory", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, filepath.Join(dir, "file.txt"), 100)

		nestedDir := filepath.Join(dir, "nested")
		if err := os.Mkdir(nestedDir, 0750); err != nil {
			t.Fatal(err)
		}
		createFile(t, filepath.Join(nestedDir, "nested.txt"), 200)

		got, err := GetPathSize(dir, true, false, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got != "300B" {
			t.Errorf("expected 300B, got %s", got)
		}
	})

	t.Run("hidden files are ignored", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, filepath.Join(dir, "visible.txt"), 100)
		createFile(t, filepath.Join(dir, ".hidden.txt"), 200)

		got, err := GetPathSize(dir, false, false, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got != "100B" {
			t.Errorf("expected 100B, got %s", got)
		}
	})

	t.Run("include hidden files", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, filepath.Join(dir, "visible.txt"), 100)
		createFile(t, filepath.Join(dir, ".hidden.txt"), 200)

		got, err := GetPathSize(dir, false, false, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got != "300B" {
			t.Errorf("expected 300B, got %s", got)
		}
	})

	t.Run("human readable format", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "large.bin")
		createFile(t, path, 1024)

		got, err := GetPathSize(path, false, true, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got != "1.0KB" {
			t.Errorf("expected 1.0KB, got %s", got)
		}
	})

	t.Run("nonexistent path", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing.txt")

		_, err := GetPathSize(path, false, false, false)
		if err == nil {
			t.Error("expected an error for nonexistent path")
		}
	})
}
