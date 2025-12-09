package logger

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Level represents the logging level
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

func (l Level) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Logger provides structured logging with progress tracking
type Logger struct {
	mu       sync.Mutex
	level    Level
	output   io.Writer
	progress *Progress
}

// Progress tracks scraping progress
type Progress struct {
	Total     int
	Processed int
	Success   int
	Failed    int
	StartTime time.Time
}

// New creates a new logger instance
func New(level Level) *Logger {
	return &Logger{
		level:  level,
		output: os.Stdout,
		progress: &Progress{
			StartTime: time.Now(),
		},
	}
}

// SetOutput sets the output writer
func (l *Logger) SetOutput(w io.Writer) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.output = w
}

// SetTotal sets the total number of URLs to process
func (l *Logger) SetTotal(total int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.progress.Total = total
	l.progress.StartTime = time.Now()
}

// IncrementSuccess increments the success counter
func (l *Logger) IncrementSuccess() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.progress.Processed++
	l.progress.Success++
}

// IncrementFailed increments the failed counter
func (l *Logger) IncrementFailed() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.progress.Processed++
	l.progress.Failed++
}

// GetProgress returns current progress stats
func (l *Logger) GetProgress() Progress {
	l.mu.Lock()
	defer l.mu.Unlock()
	return *l.progress
}

// GetSuccessRate returns the current success rate
func (l *Logger) GetSuccessRate() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.progress.Processed == 0 {
		return 0
	}
	return float64(l.progress.Success) / float64(l.progress.Processed) * 100
}

func (l *Logger) log(level Level, format string, args ...interface{}) {
	if level < l.level {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	fmt.Fprintf(l.output, "[%s] [%s] %s\n", timestamp, level.String(), message)
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// PrintProgress prints the current progress summary
func (l *Logger) PrintProgress() {
	l.mu.Lock()
	defer l.mu.Unlock()

	elapsed := time.Since(l.progress.StartTime).Seconds()
	rate := float64(l.progress.Processed) / elapsed
	successRate := float64(0)
	if l.progress.Processed > 0 {
		successRate = float64(l.progress.Success) / float64(l.progress.Processed) * 100
	}

	fmt.Fprintf(l.output, "\n=== Scraping Progress ===\n")
	fmt.Fprintf(l.output, "Total URLs: %d\n", l.progress.Total)
	fmt.Fprintf(l.output, "Processed:  %d (%.1f%%)\n", l.progress.Processed, float64(l.progress.Processed)/float64(l.progress.Total)*100)
	fmt.Fprintf(l.output, "Success:    %d\n", l.progress.Success)
	fmt.Fprintf(l.output, "Failed:     %d\n", l.progress.Failed)
	fmt.Fprintf(l.output, "Success Rate: %.1f%%\n", successRate)
	fmt.Fprintf(l.output, "Elapsed:    %.2fs\n", elapsed)
	fmt.Fprintf(l.output, "Rate:       %.2f URLs/sec\n", rate)
	fmt.Fprintf(l.output, "=========================\n")
}

// PrintFinalSummary prints the final scraping summary
func (l *Logger) PrintFinalSummary() {
	l.PrintProgress()
}
