package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
)

var (
	noColor bool
)

func init() {
	flag.BoolVar(&noColor, "no-color", false, "disable color output")
	flag.Parse()

	// Check NO_COLOR environment variable
	if os.Getenv("NO_COLOR") != "" {
		noColor = true
	}
}

func main() {
	args := flag.Args()

	if len(args) == 0 {
		// Pipeline mode: annotate stdin
		annotateStream(os.Stdin, "stdin")
	} else {
		// Command execution mode
		runCommand(args)
	}
}

func runCommand(args []string) {
	var cmd *exec.Cmd
	if len(args) == 1 {
		cmd = exec.Command(args[0])
	} else {
		cmd = exec.Command(args[0], args[1:]...)
	}

	// Get pipes for stdout and stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating stdout pipe: %v\n", err)
		os.Exit(1)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating stderr pipe: %v\n", err)
		os.Exit(1)
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting command: %v\n", err)
		os.Exit(1)
	}

	// Create channels for synchronization
	done := make(chan bool, 2)

	// Process stdout and stderr concurrently
	go func() {
		annotateStream(stdout, "stdout")
		done <- true
	}()

	go func() {
		annotateStream(stderr, "stderr")
		done <- true
	}()

	// Wait for both streams to finish
	<-done
	<-done

	// Wait for command to complete
	if err := cmd.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		os.Exit(1)
	}
}

func annotateStream(reader io.Reader, streamName string) {
	scanner := bufio.NewScanner(reader)
	var lastTime time.Time
	firstLine := true

	for scanner.Scan() {
		now := time.Now()

		// Calculate timestamps
		absoluteTime := now.Format("15:04:05.000")

		var relativeTime string
		var delta time.Duration
		if firstLine {
			relativeTime = "+0ms"
			firstLine = false
			delta = 0
		} else {
			delta = now.Sub(lastTime)
			relativeTime = formatDelta(delta)
		}
		lastTime = now

		// Determine if we should highlight (>500ms)
		shouldHighlight := false
		if !noColor && delta > 500*time.Millisecond {
			shouldHighlight = true
		}

		// Format and print the line
		line := scanner.Text()
		printAnnotatedLine(absoluteTime, relativeTime, line, shouldHighlight)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading stream: %v\n", err)
	}
}

func formatDelta(d time.Duration) string {
	ms := d.Milliseconds()
	if ms < 1000 {
		return fmt.Sprintf("+%dms", ms)
	}
	// For larger values, show seconds with decimal
	seconds := float64(ms) / 1000.0
	return fmt.Sprintf("+%.3fs", seconds)
}

func printAnnotatedLine(absoluteTime, relativeTime, line string, highlight bool) {
	var prefix string
	if highlight {
		// Highlight the relative timestamp for slow lines
		prefix = fmt.Sprintf("[%s %s%s%s]", absoluteTime, colorRed, relativeTime, colorReset)
	} else if !noColor {
		// Normal coloring
		prefix = fmt.Sprintf("[%s %s%s%s]", absoluteTime, colorYellow, relativeTime, colorReset)
	} else {
		// No color
		prefix = fmt.Sprintf("[%s %s]", absoluteTime, relativeTime)
	}

	fmt.Printf("%s %s\n", prefix, line)
}
