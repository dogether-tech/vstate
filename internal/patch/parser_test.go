package patch

import (
	"testing"
)

func TestParseSimpleBlock(t *testing.T) {
	input := `FILE: cmd/main.go
<<<<<< SEARCH
func main() {
	fmt.Println("hello")
}
======
func main() {
	fmt.Println("hello world")
}
>>>>>>`

	blocks, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(blocks))
	}

	b := blocks[0]
	if b.FilePath != "cmd/main.go" {
		t.Errorf("expected file path 'cmd/main.go', got %q", b.FilePath)
	}
	if b.SearchBlock != "func main() {\n\tfmt.Println(\"hello\")\n}" {
		t.Errorf("unexpected search block: %q", b.SearchBlock)
	}
	if b.ReplaceBlock != "func main() {\n\tfmt.Println(\"hello world\")\n}" {
		t.Errorf("unexpected replace block: %q", b.ReplaceBlock)
	}
}

func TestParseMultipleBlocks(t *testing.T) {
	input := `FILE: a.go
<<<<<< SEARCH
old1
======
new1
>>>>>>
FILE: b.go
<<<<<< SEARCH
old2
======
new2
>>>>>>`

	blocks, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(blocks))
	}
	if blocks[0].FilePath != "a.go" {
		t.Errorf("block 0: expected file 'a.go', got %q", blocks[0].FilePath)
	}
	if blocks[1].FilePath != "b.go" {
		t.Errorf("block 1: expected file 'b.go', got %q", blocks[1].FilePath)
	}
}

func TestParseNewFile(t *testing.T) {
	input := `FILE: new_file.go
<<<<<< SEARCH
======
package main

func NewFunc() {}
>>>>>>`

	blocks, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(blocks))
	}
	if blocks[0].SearchBlock != "" {
		t.Errorf("expected empty search block for new file, got %q", blocks[0].SearchBlock)
	}
	if blocks[0].ReplaceBlock == "" {
		t.Error("expected non-empty replace block for new file")
	}
}

func TestParseWithSurroundingJunk(t *testing.T) {
	input := `Here is the change you requested:

FILE: main.go
<<<<<< SEARCH
old code
======
new code
>>>>>>

Hope that helps!`

	blocks, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(blocks))
	}
	if blocks[0].SearchBlock != "old code" {
		t.Errorf("unexpected search block: %q", blocks[0].SearchBlock)
	}
}

func TestParseMultipleBlocksSameFile(t *testing.T) {
	input := `FILE: handler.go
<<<<<< SEARCH
func A() {}
======
func A() { log.Println("a") }
>>>>>>
<<<<<< SEARCH
func B() {}
======
func B() { log.Println("b") }
>>>>>>`

	blocks, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(blocks))
	}
	if blocks[0].FilePath != "handler.go" || blocks[1].FilePath != "handler.go" {
		t.Error("expected both blocks to reference handler.go")
	}
}

func TestParseEmptyInput(t *testing.T) {
	blocks, err := Parse("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(blocks) != 0 {
		t.Fatalf("expected 0 blocks, got %d", len(blocks))
	}
}
