package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRootCommandStdinToStdout(t *testing.T) {
	stdout, stderr, err := executeRoot(t, []string{}, "alpha\nbeta\n")
	if err != nil {
		t.Fatalf("execute returned error: %v", err)
	}
	if stdout != "alpha beta\n" {
		t.Fatalf("stdout mismatch:\nwant %q\n got %q", "alpha beta\n", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr mismatch: %q", stderr)
	}
}

func TestRootCommandFileToStdout(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input.md")
	if err := os.WriteFile(path, []byte("file\ncontent\n"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	stdout, _, err := executeRoot(t, []string{path}, "")
	if err != nil {
		t.Fatalf("execute returned error: %v", err)
	}
	if stdout != "file content\n" {
		t.Fatalf("stdout mismatch:\nwant %q\n got %q", "file content\n", stdout)
	}
}

func TestRootCommandInPlaceRewritesFileAndPreservesMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input.md")
	if err := os.WriteFile(path, []byte("file\ncontent\n"), 0o640); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	stdout, _, err := executeRoot(t, []string{"--in-place", path}, "")
	if err != nil {
		t.Fatalf("execute returned error: %v", err)
	}
	if stdout != "" {
		t.Fatalf("stdout mismatch: %q", stdout)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read rewritten file: %v", err)
	}
	if string(got) != "file content\n" {
		t.Fatalf("file mismatch:\nwant %q\n got %q", "file content\n", string(got))
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat rewritten file: %v", err)
	}
	if gotMode := info.Mode().Perm(); gotMode != 0o640 {
		t.Fatalf("mode mismatch: want %v got %v", os.FileMode(0o640), gotMode)
	}
}

func TestRootCommandInPlaceFollowsSymlinkToTarget(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.md")
	if err := os.WriteFile(target, []byte("file\ncontent\n"), 0o640); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	link := filepath.Join(dir, "link.md")
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	stdout, _, err := executeRoot(t, []string{"--in-place", link}, "")
	if err != nil {
		t.Fatalf("execute returned error: %v", err)
	}
	if stdout != "" {
		t.Fatalf("stdout mismatch: %q", stdout)
	}

	// The link survives, still pointing at the target.
	linkInfo, err := os.Lstat(link)
	if err != nil {
		t.Fatalf("lstat link: %v", err)
	}
	if linkInfo.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link no longer a symlink: mode %v", linkInfo.Mode())
	}
	rest, err := os.Readlink(link)
	if err != nil {
		t.Fatalf("readlink: %v", err)
	}
	if rest != target {
		t.Fatalf("link target mismatch: want %q got %q", target, rest)
	}

	// The target was rewritten, mode preserved.
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if string(got) != "file content\n" {
		t.Fatalf("target mismatch:\nwant %q\n got %q", "file content\n", string(got))
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat target: %v", err)
	}
	if gotMode := info.Mode().Perm(); gotMode != 0o640 {
		t.Fatalf("mode mismatch: want %v got %v", os.FileMode(0o640), gotMode)
	}
}

func TestRootCommandInPlaceFollowsSymlinkChain(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.md")
	if err := os.WriteFile(target, []byte("file\ncontent\n"), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	link1 := filepath.Join(dir, "link1.md")
	if err := os.Symlink(target, link1); err != nil {
		t.Fatalf("create symlink: %v", err)
	}
	link2 := filepath.Join(dir, "link2.md")
	if err := os.Symlink(link1, link2); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	if _, _, err := executeRoot(t, []string{"--in-place", link2}, ""); err != nil {
		t.Fatalf("execute returned error: %v", err)
	}

	for _, l := range []string{link1, link2} {
		info, err := os.Lstat(l)
		if err != nil {
			t.Fatalf("lstat %s: %v", l, err)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("%s no longer a symlink: mode %v", l, info.Mode())
		}
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if string(got) != "file content\n" {
		t.Fatalf("target mismatch:\nwant %q\n got %q", "file content\n", string(got))
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat target: %v", err)
	}
	if gotMode := info.Mode().Perm(); gotMode != 0o600 {
		t.Fatalf("mode mismatch: want %v got %v", os.FileMode(0o600), gotMode)
	}
}

func TestRootCommandInPlaceBrokenSymlinkReturnsError(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "broken.md")
	if err := os.Symlink(filepath.Join(dir, "missing-target.md"), link); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	_, _, err := executeRoot(t, []string{"--in-place", link}, "")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "stat ") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRootCommandInPlaceRequiresFileArgument(t *testing.T) {
	_, _, err := executeRoot(t, []string{"--in-place"}, "")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--in-place requires a file argument") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRootCommandMissingFileReturnsWrappedError(t *testing.T) {
	_, _, err := executeRoot(t, []string{filepath.Join(t.TempDir(), "missing.md")}, "")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "open ") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func executeRoot(t *testing.T, args []string, stdin string) (string, string, error) {
	t.Helper()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	opts := &rootOptions{
		stdin:  strings.NewReader(stdin),
		stdout: &stdout,
		stderr: &stderr,
	}
	cmd := newRootCmd(opts)
	cmd.SetArgs(args)

	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}
