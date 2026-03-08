package patch

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApplyExactMatch(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.go")
	original := "func Hello() {\n\tfmt.Println(\"hi\")\n}\n"
	os.WriteFile(file, []byte(original), 0o644)

	blocks := []PatchBlock{
		{
			FilePath:     "test.go",
			SearchBlock:  "func Hello() {\n\tfmt.Println(\"hi\")\n}",
			ReplaceBlock: "func Hello() {\n\tfmt.Println(\"hello world\")\n}",
		},
	}

	results := Apply(blocks, dir)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Error != nil {
		t.Fatalf("unexpected error: %v", results[0].Error)
	}

	content, _ := os.ReadFile(file)
	expected := "func Hello() {\n\tfmt.Println(\"hello world\")\n}\n"
	if string(content) != expected {
		t.Errorf("unexpected content: %q", string(content))
	}
}

func TestApplyNewFile(t *testing.T) {
	dir := t.TempDir()
	subdir := filepath.Join(dir, "sub")

	blocks := []PatchBlock{
		{
			FilePath:     "sub/new.go",
			SearchBlock:  "",
			ReplaceBlock: "package sub\n",
		},
	}

	results := Apply(blocks, dir)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Error != nil {
		t.Fatalf("unexpected error: %v", results[0].Error)
	}
	if !results[0].IsNew {
		t.Error("expected IsNew to be true")
	}

	content, err := os.ReadFile(filepath.Join(subdir, "new.go"))
	if err != nil {
		t.Fatalf("read new file: %v", err)
	}
	if string(content) != "package sub\n" {
		t.Errorf("unexpected content: %q", string(content))
	}
}

func TestApplySearchNotFound(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.go")
	os.WriteFile(file, []byte("func A() {}\n"), 0o644)

	blocks := []PatchBlock{
		{
			FilePath:     "test.go",
			SearchBlock:  "func NonExistent() {}",
			ReplaceBlock: "func Replaced() {}",
		},
	}

	results := Apply(blocks, dir)
	if results[0].Error == nil {
		t.Error("expected error for non-matching search block")
	}
}

func TestApplyWhitespaceFallback(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.go")
	original := "func Hello() {   \n\tfmt.Println(\"hi\")   \n}\n"
	os.WriteFile(file, []byte(original), 0o644)

	blocks := []PatchBlock{
		{
			FilePath:     "test.go",
			SearchBlock:  "func Hello() {\n\tfmt.Println(\"hi\")\n}",
			ReplaceBlock: "func Hello() {\n\tfmt.Println(\"hello\")\n}",
		},
	}

	results := Apply(blocks, dir)
	if results[0].Error != nil {
		t.Fatalf("expected whitespace fallback to work, got error: %v", results[0].Error)
	}
}

func TestApplyMultipleBlocks(t *testing.T) {
	dir := t.TempDir()
	fileA := filepath.Join(dir, "a.go")
	fileB := filepath.Join(dir, "b.go")
	os.WriteFile(fileA, []byte("old A\n"), 0o644)
	os.WriteFile(fileB, []byte("old B\n"), 0o644)

	blocks := []PatchBlock{
		{FilePath: "a.go", SearchBlock: "old A", ReplaceBlock: "new A"},
		{FilePath: "b.go", SearchBlock: "old B", ReplaceBlock: "new B"},
	}

	results := Apply(blocks, dir)
	for _, r := range results {
		if r.Error != nil {
			t.Errorf("error on %s: %v", r.FilePath, r.Error)
		}
	}

	contentA, _ := os.ReadFile(fileA)
	if string(contentA) != "new A\n" {
		t.Errorf("unexpected content in a.go: %q", string(contentA))
	}
	contentB, _ := os.ReadFile(fileB)
	if string(contentB) != "new B\n" {
		t.Errorf("unexpected content in b.go: %q", string(contentB))
	}
}

func TestFormatDiffNewFile(t *testing.T) {
	block := PatchBlock{
		FilePath:     "new.go",
		SearchBlock:  "",
		ReplaceBlock: "package main\n",
	}
	diff := FormatDiff(block)
	if diff == "" {
		t.Error("expected non-empty diff output")
	}
}

func TestFormatDiffModifiedFile(t *testing.T) {
	block := PatchBlock{
		FilePath:     "main.go",
		SearchBlock:  "old code",
		ReplaceBlock: "new code",
	}
	diff := FormatDiff(block)
	if diff == "" {
		t.Error("expected non-empty diff output")
	}
}
