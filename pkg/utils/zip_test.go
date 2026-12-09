package utils

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func createZipBytes(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zw.Create(%q): %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("w.Write(%q): %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zw.Close: %v", err)
	}
	return buf.Bytes()
}

func TestExtractZipFile_SecurityAndEdgeCases(t *testing.T) {
	maliciousEntries := []string{
		"../../etc/passwd",
		`..\..\evil.txt`,
		"sub/../../evil.txt",
		"/etc/passwd",
		`\Windows\System32\evil.dll`,
	}

	for _, entry := range maliciousEntries {
		t.Run("rejects_"+entry, func(t *testing.T) {
			zipPath := filepath.Join(t.TempDir(), "bad.zip")
			data := createZipBytes(t, map[string]string{entry: "pwned"})
			if err := os.WriteFile(zipPath, data, 0o644); err != nil {
				t.Fatal(err)
			}

			targetDir := filepath.Join(t.TempDir(), "out")
			err := ExtractZipFile(zipPath, targetDir)
			if err == nil {
				t.Fatalf("expected error for malicious entry %q, got nil", entry)
			}
		})
	}

	t.Run("extracts valid nested files", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "good.zip")
		data := createZipBytes(t, map[string]string{
			"SKILL.md":          "# Hello",
			"scripts/helper.sh": "echo ok",
		})
		if err := os.WriteFile(zipPath, data, 0o644); err != nil {
			t.Fatal(err)
		}

		targetDir := filepath.Join(t.TempDir(), "out")
		if err := ExtractZipFile(zipPath, targetDir); err != nil {
			t.Fatalf("ExtractZipFile unexpected error: %v", err)
		}

		got, err := os.ReadFile(filepath.Join(targetDir, "scripts", "helper.sh"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "echo ok" {
			t.Fatalf("got %q, want %q", string(got), "echo ok")
		}
	})

	t.Run("extracts to relative dot targetDir", func(t *testing.T) {
		workDir := t.TempDir()
		zipPath := filepath.Join(workDir, "dot.zip")
		data := createZipBytes(t, map[string]string{"hello.txt": "world"})
		if err := os.WriteFile(zipPath, data, 0o644); err != nil {
			t.Fatal(err)
		}

		origWd, wdErr := os.Getwd()
		if wdErr != nil {
			t.Fatal(wdErr)
		}
		if err := os.Chdir(workDir); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chdir(origWd) })

		if err := ExtractZipFile(zipPath, "."); err != nil {
			t.Fatalf("ExtractZipFile(., .) unexpected error: %v", err)
		}
		got, err := os.ReadFile(filepath.Join(workDir, "hello.txt"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "world" {
			t.Fatalf("got %q, want %q", string(got), "world")
		}
	})
}
