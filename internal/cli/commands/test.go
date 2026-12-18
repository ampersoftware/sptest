package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ampersoftware/sptest/internal/console"
	"github.com/ampersoftware/sptest/pkg/sourcemod"
	"github.com/ampersoftware/sptest/pkg/sptest"
)

// NewTestCommand returns `sptest test`, which compiles SourcePawn test files
// and runs their Test_ functions.
func NewTestCommand() console.Command {
	var (
		version  string
		includes []string
		gameRoot string
		game     string
		filter   string
		run      string
		list     bool
		coverage bool
		profile  string
		jsonOut  bool
	)
	return console.NewCommand("test", func(c console.Command, args []string) error {
		var opts []sptest.Option
		if version != "" {
			opts = append(opts, sptest.WithVersion(version))
		}
		if len(includes) > 0 {
			opts = append(opts, sptest.WithIncludeURL(includes...))
		}
		if gameRoot != "" {
			opts = append(opts, sptest.WithGameRoot(gameRoot))
		}
		if game != "" {
			opts = append(opts, sptest.WithGame(game))
		}

		selected, err := testSelector(filter, run)
		var sources []string
		if err == nil {
			sources, err = findTestFiles(args)
		}
		if jsonOut {
			runner := newJSONRunner(c.Output(), opts, selected)
			if err != nil {
				return runner.Fail(err)
			}
			return runner.Run(sources, list, coverage || profile != "", profile)
		}
		if err != nil {
			c.Components().Error(err.Error())
			return console.ErrFailure
		}

		var failed, warned []sptest.Result
		skipped := 0
		var reports [][]sptest.FileCoverage
		total := 0
		start := time.Now()
		for _, source := range sources {
			var suite sptest.Suite
			err = c.Components().Task(c.Context(), "Compiling "+source, func(context.Context) error {
				var compileErr error
				suite, compileErr = sptest.Compile(source, opts...)
				return compileErr
			})
			if err != nil {
				c.Components().Error(err.Error())
				return console.ErrFailure
			}
			for _, name := range suite.Tests() {
				if !selected(name) {
					continue
				}
				total++
				if list {
					c.Components().Line(name)
					continue
				}
				result := suite.Run(name)
				duration := result.Duration.Round(time.Millisecond).String()
				if result.Skipped {
					c.Components().Detail(name, "SKIP")
					c.Components().Line("  " + result.SkipReason)
					skipped++
					continue
				}
				if result.Warned() {
					c.Components().Caution(name, duration)
					warned = append(warned, result)
					continue
				}
				if result.Passed() {
					c.Components().Pass(name, duration)
					continue
				}
				c.Components().Fail(name, duration)
				failed = append(failed, result)
			}
			reports = append(reports, suite.Coverage())
		}

		for _, result := range warned {
			c.Components().Warn(result.Name)
			c.Components().Line(strings.Join(result.Warnings, "\n"))
		}
		for _, result := range failed {
			c.Components().Error(result.Name)
			c.Components().Line(result.Err.Error())
		}
		if !list && (coverage || profile != "") {
			if err = writeCoverage(c, sptest.MergeCoverage(reports...), profile); err != nil {
				c.Components().Error(err.Error())
				return console.ErrFailure
			}
		}
		elapsed := time.Since(start).Round(time.Millisecond)
		switch {
		case list && total > 0:
		case total == 0:
			c.Components().Warn("No tests matched.")
		case len(failed) > 0:
			c.Components().Error(fmt.Sprintf("%d of %d tests failed (%s).", len(failed), total, elapsed))
			return console.ErrFailure
		case len(warned) > 0 || skipped > 0:
			summary := fmt.Sprintf("%d tests passed", total-skipped)
			if len(warned) > 0 {
				summary += fmt.Sprintf(", %d with warnings", len(warned))
			}
			if skipped > 0 {
				summary += fmt.Sprintf(", %d skipped", skipped)
			}
			c.Components().Warn(fmt.Sprintf("%s (%s).", summary, elapsed))
		default:
			c.Components().Success(fmt.Sprintf("%d tests passed (%s).", total, elapsed))
		}
		return nil
	}).
		SetUsage("[file|dir|glob|dir/...]...").
		SetDescription("Run the Test_ functions of SourcePawn test files (*"+testFileSuffix+"). Arguments may be files, "+
			"directories, glob patterns or dir/... for a directory and everything under it; none means the current directory.").
		StringFlag(&version, "sm", "", "SourceMod version to compile with (default from sptest.json, else "+sptest.DefaultVersion+").").
		StringSliceFlag(&includes, "include", nil, "URL of a third-party .inc to download onto the include path (repeatable).").
		StringFlag(&gameRoot, "game-root", "", "Directory standing in for addons/sourcemod (gamedata/, configs/).").
		StringFlag(&game, "game", "", "Game folder of the game to run as: "+strings.Join(sourcemod.Games(), ", ")+
			" (default from "+sptest.GameEnv+", then sptest.json, else "+sourcemod.DefaultGame+").").
		StringFlag(&filter, "filter", "", "Only run tests whose name contains this text.").
		StringFlag(&run, "run", "", "Only run tests whose name matches this regular expression, such as '^Test_Spawns$'.").
		BoolFlagP(&list, "list", "", false, "List the tests that would run instead of running them.").
		BoolFlagP(&jsonOut, "json", "", false, "Write one JSON event per line, for editors and other tools, instead of the report.").
		BoolFlagP(&coverage, "coverage", "", false, "Show how much of the plugin the tests ran, and which lines they missed.").
		StringFlag(&profile, "coverage-profile", "", "Write the coverage to this file as an LCOV tracefile (implies --coverage).")
}

// testSelector returns whether a test named name is to run: its name must
// contain filter, ignoring case, and match the regular expression run. Either
// may be "" to allow every name.
func testSelector(filter, run string) (func(name string) bool, error) {
	var pattern *regexp.Regexp
	if run != "" {
		var err error
		if pattern, err = regexp.Compile(run); err != nil {
			return nil, fmt.Errorf("--run: %w", err)
		}
	}
	filter = strings.ToLower(filter)
	return func(name string) bool {
		if filter != "" && !strings.Contains(strings.ToLower(name), filter) {
			return false
		}
		return pattern == nil || pattern.MatchString(name)
	}, nil
}

// testFileSuffix ends the name of every file `sptest test` runs, as _test.go
// does for `go test`.
const testFileSuffix = "_test.sp"

// findTestFiles expands patterns into the sorted test files they name. A
// pattern is a file, which must end in testFileSuffix; a directory, standing
// for the test files directly in it; a glob, keeping the matching test files;
// or dir/..., standing for the test files in dir and every directory under it
// except hidden ones. No patterns means the current directory.
func findTestFiles(patterns []string) ([]string, error) {
	if len(patterns) == 0 {
		patterns = []string{"."}
	}
	seen := map[string]bool{}
	var files []string
	matched := 0
	add := func(path string) {
		matched++
		path = filepath.Clean(path)
		if !seen[path] {
			seen[path] = true
			files = append(files, path)
		}
	}
	for _, pattern := range patterns {
		matched = 0
		switch {
		case pattern == "..." || strings.HasSuffix(pattern, "/...") || strings.HasSuffix(pattern, `\...`):
			root := strings.TrimSuffix(pattern, "...")
			if root == "" {
				root = "."
			}
			err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if entry.IsDir() && path != root && strings.HasPrefix(entry.Name(), ".") {
					return filepath.SkipDir
				}
				if !entry.IsDir() && strings.HasSuffix(entry.Name(), testFileSuffix) {
					add(path)
				}
				return nil
			})
			if err != nil {
				return nil, err
			}
		case strings.ContainsAny(pattern, "*?["):
			matches, err := filepath.Glob(pattern)
			if err != nil {
				return nil, fmt.Errorf("pattern %s: %w", pattern, err)
			}
			for _, match := range matches {
				if info, statErr := os.Stat(match); statErr == nil && !info.IsDir() && strings.HasSuffix(match, testFileSuffix) {
					add(match)
				}
			}
		default:
			info, err := os.Stat(pattern)
			if err != nil {
				return nil, err
			}
			if !info.IsDir() {
				if !strings.HasSuffix(pattern, testFileSuffix) {
					return nil, fmt.Errorf("%s is not a test file: test file names end in %s", pattern, testFileSuffix)
				}
				add(pattern)
				break
			}
			matches, err := filepath.Glob(filepath.Join(pattern, "*"+testFileSuffix))
			if err != nil {
				return nil, err
			}
			for _, match := range matches {
				add(match)
			}
		}
		if matched == 0 {
			return nil, fmt.Errorf("no test files (*%s) match %s", testFileSuffix, pattern)
		}
	}
	sort.Strings(files)
	return files, nil
}

// writeCoverage shows each plugin file's line coverage with the lines no test
// ran, then the total, and writes files to profile as LCOV unless it is "".
func writeCoverage(c console.Command, files []sptest.FileCoverage, profile string) error {
	if len(files) == 0 {
		c.Components().Warn("No plugin code to measure coverage of: only the test files and includes have code.")
		return nil
	}
	c.Components().Info("Coverage")
	wd, _ := os.Getwd()
	lines, covered := 0, 0
	for _, file := range files {
		lines += len(file.Lines)
		covered += file.Covered()
		path := file.Path
		if rel, err := filepath.Rel(wd, path); err == nil && !strings.HasPrefix(rel, "..") {
			path = filepath.ToSlash(rel)
		}
		percent := fmt.Sprintf("%.1f%%", file.Percent())
		if file.Covered() == len(file.Lines) {
			c.Components().Pass(path, percent)
			continue
		}
		c.Components().Detail(path, percent)
		var missed []string
		for _, lineRange := range file.MissedRanges() {
			if lineRange[0] == lineRange[1] {
				missed = append(missed, strconv.Itoa(lineRange[0]))
			} else {
				missed = append(missed, fmt.Sprintf("%d-%d", lineRange[0], lineRange[1]))
			}
		}
		c.Components().Line("  missed lines " + strings.Join(missed, ", "))
	}
	c.Components().Detail("Total", fmt.Sprintf("%.1f%% (%d of %d lines)", float64(covered)*100/float64(lines), covered, lines))

	if profile == "" {
		return nil
	}
	out, err := os.Create(profile)
	if err != nil {
		return err
	}
	if err = sptest.WriteLCOV(out, files); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
