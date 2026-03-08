package ui

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"

	goAnsi "github.com/k0kubun/go-ansi"
	"github.com/schollz/progressbar/v3"
)

var sizeRe = regexp.MustCompile(`([\d.]+)\s*(GB|MB|KB|B)\s*/\s*([\d.]+)\s*(GB|MB|KB|B)`)
var pctRe = regexp.MustCompile(`(\d+)%`)

type progressState struct {
	mu       sync.Mutex
	bar      *progressbar.ProgressBar
	writer   io.Writer
	label    string
	totalSet bool
}

func RunCommandWithProgress(label string, cmd *exec.Cmd) error {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start command: %w", err)
	}

	w := goAnsi.NewAnsiStdout()
	state := &progressState{
		writer: w,
		label:  label,
		bar:    createPercentBar(w, label),
	}

	go state.scan(stderr)
	state.scan(stdout)

	waitErr := cmd.Wait()

	state.mu.Lock()
	if state.bar != nil {
		_ = state.bar.Finish()
	}
	state.mu.Unlock()

	fmt.Fprintln(w)
	return waitErr
}

func (s *progressState) scan(r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 4096), 64*1024)
	for scanner.Scan() {
		line := scanner.Text()
		s.processLine(line)
	}
}

func (s *progressState) processLine(line string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if m := sizeRe.FindStringSubmatch(line); len(m) > 4 {
		current := parseSizeBytes(m[1], m[2])
		total := parseSizeBytes(m[3], m[4])

		if total > 0 && !s.totalSet {
			s.bar = createBytesBar(s.writer, s.label, total)
			s.totalSet = true
		}

		if s.totalSet && current > 0 {
			_ = s.bar.Set64(current)
		}
		return
	}

	if m := pctRe.FindStringSubmatch(line); len(m) > 1 {
		v, err := strconv.ParseInt(m[1], 10, 64)
		if err == nil && !s.totalSet {
			_ = s.bar.Set(int(v))
		}
	}
}

func createPercentBar(w io.Writer, label string) *progressbar.ProgressBar {
	return progressbar.NewOptions64(100,
		progressbar.OptionSetWriter(w),
		progressbar.OptionSetDescription("  "+label),
		progressbar.OptionSetWidth(30),
		progressbar.OptionShowBytes(false),
		progressbar.OptionSetPredictTime(false),
		progressbar.OptionClearOnFinish(),
		progressbar.OptionOnCompletion(func() {
			fmt.Fprintf(w, "\x1b[2K\r  ✓ %s\n", label)
		}),
	)
}

func createBytesBar(w io.Writer, label string, totalBytes int64) *progressbar.ProgressBar {
	return progressbar.NewOptions64(totalBytes,
		progressbar.OptionSetWriter(w),
		progressbar.OptionSetDescription("  "+label),
		progressbar.OptionSetWidth(30),
		progressbar.OptionShowBytes(true),
		progressbar.OptionSetPredictTime(true),
		progressbar.OptionShowCount(),
		progressbar.OptionClearOnFinish(),
		progressbar.OptionOnCompletion(func() {
			fmt.Fprintf(w, "\x1b[2K\r  ✓ %s\n", label)
		}),
	)
}

func parseSizeBytes(val, unit string) int64 {
	v, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return 0
	}
	switch strings.ToUpper(unit) {
	case "B":
		return int64(v)
	case "KB":
		return int64(v * 1024)
	case "MB":
		return int64(v * 1024 * 1024)
	case "GB":
		return int64(v * 1024 * 1024 * 1024)
	}
	return int64(v)
}
