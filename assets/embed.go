package assets

import (
	"embed"
	"io/fs"
	"sort"
	"strings"
)

//go:embed rules/*.mdc contexts/general/*.md
var embeddedFS embed.FS

func RuleFileNames() ([]string, error) {
	entries, err := fs.ReadDir(embeddedFS, "rules")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names, nil
}

func RuleFile(name string) ([]byte, error) {
	return embeddedFS.ReadFile("rules/" + name)
}

func GeneralContextFileNames() ([]string, error) {
	entries, err := fs.ReadDir(embeddedFS, "contexts/general")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names, nil
}

func GeneralContextFile(name string) ([]byte, error) {
	return embeddedFS.ReadFile("contexts/general/" + name)
}
