package commands

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ampersoftware/sptest/internal/console"
	"github.com/ampersoftware/sptest/internal/toolchain"
	"github.com/ampersoftware/sptest/pkg/sptest"
	"github.com/ampersoftware/sptest/pkg/vm"
)

var (
	// spcompDiagnostic matches the line spcomp starts a diagnostic with, such as
	// `plugin.sp(12) : error 017: undefined symbol "x"` or, for a range,
	// `plugin.sp(12 -- 14) : warning 204: ...`.
	spcompDiagnostic = regexp.MustCompile(`^(.+?)\((\d+)(?:\s*--\s*(\d+))?\)\s*:\s*(fatal error|error|warning)\s+(\d+)\s*:\s*(.*)$`)
	// spcompExcerpt matches the source line spcomp quotes under a diagnostic,
	// such as `    12 | int x = y;`.
	spcompExcerpt = regexp.MustCompile(`^\s*\d+ \| `)
	// spcompCaret matches the line under the excerpt that points at the column.
	spcompCaret = regexp.MustCompile(`^-*\^\s*$`)
)

func newJSONRunner(output io.Writer, opts []sptest.Option, selected func(name string) bool) *jsonRunner {
	return &jsonRunner{encoder: json.NewEncoder(output), opts: opts, selected: selected}
}

// jsonRunner runs test files for `sptest test --json`, writing what happens
// as one testEvent per line for editors and other tools to read.
type jsonRunner struct {
	encoder  *json.Encoder
	opts     []sptest.Option
	selected func(name string) bool
}

// Run compiles each source and runs its selected tests, or only reports them
// when list is set, then writes the coverage when coverage is set (and to
// profile as LCOV unless it is "") and the summary. Unlike the report it goes
// on to the next file when one does not compile. It returns
// console.ErrFailure when a file did not compile or a test failed.
func (r *jsonRunner) Run(sources []string, list, coverage bool, profile string) error {
	start := time.Now()
	summary := newTestEvent("summary", "")
	var reports [][]sptest.FileCoverage
	for _, source := range sources {
		file := r.abs(source)
		r.emit(newTestEvent("compile", file))
		suite, err := sptest.Compile(source, r.opts...)
		if errors.Is(err, sptest.ErrNoTests) {
			r.emit(newTestEvent("compiled", file)) // a test file still being written is not a failure
			continue
		}
		if err != nil {
			summary.CompileFailed++
			r.emit(r.compileFailure(file, err))
			continue
		}
		compiled := newTestEvent("compiled", file)
		for _, name := range suite.Tests() {
			if r.selected(name) {
				compiled.Tests = append(compiled.Tests, name)
			}
		}
		r.emit(compiled)
		if list {
			summary.Total += len(compiled.Tests)
			continue
		}
		for _, name := range compiled.Tests {
			run := newTestEvent("run", file)
			run.Test = name
			r.emit(run)
			result := r.result(file, suite.Run(name))
			summary.Total++
			switch {
			case result.Status == statusSkipped:
				summary.Skipped++
			case result.Status == statusFailed:
				summary.Failed++
			case len(result.Warnings) > 0:
				summary.Passed++
				summary.Warned++
			default:
				summary.Passed++
			}
			r.emit(result)
		}
		reports = append(reports, suite.Coverage())
	}

	failed := summary.Failed > 0 || summary.CompileFailed > 0
	if coverage && !list {
		files := sptest.MergeCoverage(reports...)
		event := newTestEvent("coverage", "")
		for _, file := range files {
			lines := make(map[int]uint64, len(file.Lines))
			for _, line := range file.Lines {
				lines[line.Line] = line.Count
			}
			event.Coverage = append(event.Coverage, newEventFileCoverage(file.Path, lines))
		}
		r.emit(event)
		if profile != "" {
			if err := r.writeProfile(profile, files); err != nil {
				r.emitError(err)
				failed = true
			}
		}
	}
	summary.Elapsed = time.Since(start).Seconds()
	r.emit(summary)
	if failed {
		return console.ErrFailure
	}
	return nil
}

// Fail writes err as an error event and returns console.ErrFailure, for an
// error that stops the run before any file is compiled.
func (r *jsonRunner) Fail(err error) error {
	r.emitError(err)
	return console.ErrFailure
}

// result turns how a test of file went into its result event.
func (r *jsonRunner) result(file string, result sptest.Result) testEvent {
	event := newTestEvent("result", file)
	event.Test = result.Name
	event.Elapsed = result.Duration.Seconds()
	event.Warnings = result.Warnings
	switch {
	case result.Skipped:
		event.Status, event.Message = statusSkipped, result.SkipReason
	case result.Err != nil:
		event.Status, event.Message = statusFailed, result.Err.Error()
		if runtimeErr, ok := errors.AsType[*vm.RuntimeError](result.Err); ok {
			// The stack goes in Stack, so the message keeps only what went wrong.
			event.Message = strings.Replace(event.Message, runtimeErr.Error(), runtimeErr.Message, 1)
			for _, frame := range runtimeErr.Stack {
				path := ""
				if frame.File != "" {
					path = r.abs(frame.File)
				}
				event.Stack = append(event.Stack, newEventFrame(frame.Function, path, frame.Line))
			}
		}
	default:
		event.Status = statusPassed
	}
	return event
}

// compileFailure turns why file did not compile into its compile-fail event,
// with the compiler's diagnostics when the compiler rejected it.
func (r *jsonRunner) compileFailure(file string, err error) testEvent {
	event := newTestEvent("compile-fail", file)
	event.Message = err.Error()
	if compileErr, ok := errors.AsType[*toolchain.CompileError](err); ok {
		event.Diagnostics = r.diagnostics(compileErr.Output)
	}
	return event
}

// diagnostics reads the errors and warnings out of what spcomp printed. A
// diagnostic's column comes from the caret spcomp draws under the source
// line it quotes, when it quotes one.
func (r *jsonRunner) diagnostics(output string) []eventDiagnostic {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	var diagnostics []eventDiagnostic
	for i, text := range lines {
		match := spcompDiagnostic.FindStringSubmatch(strings.TrimSpace(text))
		if match == nil {
			continue
		}
		line, _ := strconv.Atoi(match[2])
		severity := "error"
		if match[4] == "warning" {
			severity = "warning"
		}
		diagnostic := newEventDiagnostic(r.abs(match[1]), line, severity, match[5], match[6])
		if match[3] != "" {
			diagnostic.EndLine, _ = strconv.Atoi(match[3])
		}
		if i+2 < len(lines) {
			excerpt, caret := lines[i+1], strings.TrimRight(lines[i+2], " \r")
			if prefix := spcompExcerpt.FindString(excerpt); prefix != "" && spcompCaret.MatchString(caret) {
				if column := len(caret) - len(prefix); column > 0 {
					diagnostic.Column = column
				}
			}
		}
		diagnostics = append(diagnostics, diagnostic)
	}
	return diagnostics
}

// writeProfile writes files to path as an LCOV tracefile.
func (r *jsonRunner) writeProfile(path string, files []sptest.FileCoverage) error {
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	if err = sptest.WriteLCOV(out, files); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// abs returns path made absolute, or path as it is when that fails.
func (r *jsonRunner) abs(path string) string {
	if absolute, err := filepath.Abs(path); err == nil {
		return absolute
	}
	return path
}

// emitError writes err as an error event.
func (r *jsonRunner) emitError(err error) {
	event := newTestEvent("error", "")
	event.Message = err.Error()
	r.emit(event)
}

// emit writes event as one line of JSON. A failed write is dropped: with the
// output gone there is nowhere left to report it.
func (r *jsonRunner) emit(event testEvent) {
	_ = r.encoder.Encode(event)
}
