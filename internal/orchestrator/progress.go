package orchestrator

import (
	"fmt"
	"time"
)

type TerminalProgress struct {
	verbose    bool
	currentMsg string
	startTime  time.Time
}

func NewTerminalProgress(verbose bool) *TerminalProgress {
	return &TerminalProgress{
		verbose: verbose,
	}
}

func (p *TerminalProgress) Start(message string) {
	p.currentMsg = message
	p.startTime = time.Now()

	if p.verbose {
		fmt.Printf("⏳ %s...\n", message)
	}
}

func (p *TerminalProgress) Update(message string) {
	if p.verbose {
		fmt.Printf("   %s\n", message)
	}
}

func (p *TerminalProgress) Success(message string) {
	elapsed := time.Since(p.startTime)

	if p.verbose {
		fmt.Printf("✓ %s (%.2fs)\n", message, elapsed.Seconds())
	} else {
		fmt.Printf("✓ %s\n", message)
	}
}

func (p *TerminalProgress) Warn(message string) {
	fmt.Printf("⚠️  %s\n", message)
}

func (p *TerminalProgress) Error(err error) {
	fmt.Printf("❌ Error: %v\n", err)
}

func (p *TerminalProgress) Complete() {
}

type SilentProgress struct{}

func NewSilentProgress() *SilentProgress {
	return &SilentProgress{}
}

func (p *SilentProgress) Start(_ string) {}

func (p *SilentProgress) Update(_ string) {}

func (p *SilentProgress) Success(_ string) {}

func (p *SilentProgress) Warn(_ string) {}

func (p *SilentProgress) Error(_ error) {}

func (p *SilentProgress) Complete() {}
