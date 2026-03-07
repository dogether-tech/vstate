package commands

import (
	"testing"
)

func TestDetectVersionGit(t *testing.T) {
	ver, err := detectVersion("git", "--version")
	if err != nil {
		t.Skipf("git not installed, skipping: %v", err)
	}
	if ver == "" {
		t.Error("expected non-empty version string for git")
	}
}

func TestDetectVersionMissingBinary(t *testing.T) {
	_, err := detectVersion("nonexistent-binary-xyz", "--version")
	if err == nil {
		t.Error("expected error for missing binary")
	}
}

func TestAllDepsHaveRequiredFields(t *testing.T) {
	for _, dep := range allDeps() {
		if dep.Name == "" {
			t.Error("dependency has empty Name")
		}
		if dep.Binary == "" {
			t.Errorf("dependency %q has empty Binary", dep.Name)
		}
		if dep.DocFile == "" {
			t.Errorf("dependency %q has empty DocFile", dep.Name)
		}
	}
}
