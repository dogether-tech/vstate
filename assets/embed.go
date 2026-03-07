package assets

import (
	"embed"
	"io/fs"
	"sort"
	"strings"
)

//go:embed rules/*.mdc contexts/general/*.md all:skills/default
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

func SkillNames() ([]string, error) {
	entries, err := fs.ReadDir(embeddedFS, "skills/default")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names, nil
}

func SkillFile(skillName string) ([]byte, error) {
	return embeddedFS.ReadFile("skills/default/" + skillName + "/SKILL.md")
}

func SkillFiles(skillName string) (map[string][]byte, error) {
	root := "skills/default/" + skillName
	files := make(map[string][]byte)

	err := fs.WalkDir(embeddedFS, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(path, root+"/")
		content, readErr := embeddedFS.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		files[rel] = content
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
