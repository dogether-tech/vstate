package patch

import (
	"strings"
)

const (
	filePrefix     = "FILE:"
	searchMarker   = "<<<<<< SEARCH"
	dividerMarker  = "======"
	replaceMarker  = ">>>>>>"
)

type PatchBlock struct {
	FilePath     string
	SearchBlock  string
	ReplaceBlock string
}

type parseState int

const (
	stateIdle parseState = iota
	stateSearch
	stateReplace
)

func Parse(response string) ([]PatchBlock, error) {
	lines := strings.Split(response, "\n")
	var blocks []PatchBlock
	var currentFile string
	var searchLines, replaceLines []string
	state := stateIdle

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		switch state {
		case stateIdle:
			if strings.HasPrefix(trimmed, filePrefix) {
				currentFile = strings.TrimSpace(strings.TrimPrefix(trimmed, filePrefix))
				currentFile = strings.Trim(currentFile, "[]`\" ")
			} else if trimmed == searchMarker || strings.HasPrefix(trimmed, "<<<<<<") {
				state = stateSearch
				searchLines = nil
			}

		case stateSearch:
			if trimmed == dividerMarker || strings.HasPrefix(trimmed, "======") {
				state = stateReplace
				replaceLines = nil
			} else {
				searchLines = append(searchLines, line)
			}

		case stateReplace:
			if trimmed == replaceMarker || strings.HasPrefix(trimmed, ">>>>>>") {
				block := PatchBlock{
					FilePath:     currentFile,
					SearchBlock:  joinBlock(searchLines),
					ReplaceBlock: joinBlock(replaceLines),
				}
				blocks = append(blocks, block)
				state = stateIdle
			} else {
				replaceLines = append(replaceLines, line)
			}
		}
	}

	return blocks, nil
}

func joinBlock(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n")
}
