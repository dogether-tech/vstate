package ui

import (
	"fmt"
	"io"
	"sync"
	"time"

	goAnsi "github.com/k0kubun/go-ansi"
)

var defaultWriter io.Writer = goAnsi.NewAnsiStdout()

type Spinner struct {
	label  string
	frames []string
	index  int
	writer io.Writer
	done   chan struct{}
	wg     sync.WaitGroup
}

func NewSpinner(label string) *Spinner {
	return &Spinner{
		label:  label,
		frames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		writer: defaultWriter,
		done:   make(chan struct{}),
	}
}

func (s *Spinner) Start() {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(80 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-s.done:
				return
			case <-ticker.C:
				frame := s.frames[s.index%len(s.frames)]
				s.index++
				fmt.Fprintf(s.writer, "\x1b[2K\r  %s %s", frame, s.label)
			}
		}
	}()
}

func (s *Spinner) Stop(success bool) {
	close(s.done)
	s.wg.Wait()
	if success {
		fmt.Fprintf(s.writer, "\x1b[2K\r  ✓ %s\n", s.label)
	} else {
		fmt.Fprintf(s.writer, "\x1b[2K\r  ✗ %s\n", s.label)
	}
}

func RunWithSpinner(label string, fn func() error) error {
	s := NewSpinner(label)
	s.Start()
	err := fn()
	s.Stop(err == nil)
	return err
}
