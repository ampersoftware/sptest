package sptest

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ampersoftware/sptest/pkg/smx"
)

func newIncludeScanner(fakes []string, skip []string) *includeScanner {
	return &includeScanner{
		fakes: fakes,
		skip:  skip,
		aliases: map[string]string{
			"rip":         "ripext", // public Extension __ext_rip
			"ripext/json": "ripext",
			"ripext/http": "ripext",
		},
		commentPattern: regexp.MustCompile(`(?s)/\*.*?\*/`),
		includePattern: regexp.MustCompile(`(?m)^[ \t]*#[ \t]*(?:include|tryinclude)[ \t]*[<"]([^>"\r\n]+)[>"]`),
	}
}

// includeScanner finds the sptest fakes a plugin needs. Compiled plugins are
// the reliable source: the compiler has already resolved #if blocks, comments
// and includes of includes, and every extension or library include leaves a
// public variable behind (public Extension __ext_tf2items, public
// SharedPlugin __pl_tf2attributes), plus the include's own name in the debug
// file table when it holds code. Sources are read, by their #include lines,
// only for what is not compiled: every .sp and .inc file when there is no
// .smx, otherwise each .sp file without an .smx of the same name.
type includeScanner struct {
	fakes          []string          // names of the fakes there are, such as "tf2items"
	skip           []string          // absolute directories left out of the scan
	aliases        map[string]string // other names a fake's include or extension goes by, such as "rip" for ripext
	commentPattern *regexp.Regexp
	includePattern *regexp.Regexp
}

// scan walks root and returns the fakes the plugins under it need, sorted:
// from the .smx files, and from the #include lines of the sources not
// compiled into one. Hidden directories, node_modules and the
// skipped directories are left out.
func (s *includeScanner) scan(root string) ([]string, error) {
	var plugins, sources []string
	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if file != root && s.skipped(file, entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(file)) {
		case ".smx":
			plugins = append(plugins, file)
		case ".sp", ".inc":
			sources = append(sources, file)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	found := map[string]bool{}
	compiled := map[string]bool{}
	for _, file := range plugins {
		if err = s.scanPlugin(file, found); err != nil {
			return nil, err
		}
		compiled[s.stem(file)] = true
	}
	for _, file := range sources {
		if len(plugins) > 0 && (!strings.EqualFold(filepath.Ext(file), ".sp") || compiled[s.stem(file)]) {
			continue
		}
		if err = s.scanSource(file, found); err != nil {
			return nil, err
		}
	}
	matched := make([]string, 0, len(found))
	for _, fake := range s.fakes {
		if found[fake] {
			matched = append(matched, fake)
		}
	}
	return matched, nil
}

// stem returns the file name of file without its extension, lowercased.
func (s *includeScanner) stem(file string) string {
	return strings.ToLower(strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)))
}

// skipped reports whether the directory at dir, called name, is left out of the scan.
func (s *includeScanner) skipped(dir, name string) bool {
	if strings.HasPrefix(name, ".") || name == "node_modules" {
		return true
	}
	abs, err := filepath.Abs(dir)
	return err == nil && slices.Contains(s.skip, abs)
}

// scanPlugin marks in found each fake the compiled plugin at file depends on:
// through its __ext_ and __pl_ public variables, and the files its debug
// info names.
func (s *includeScanner) scanPlugin(file string, found map[string]bool) error {
	image, err := smx.ParseFile(file)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	for _, pubvar := range image.Pubvars() {
		for _, prefix := range []string{"__ext_", "__pl_"} {
			if name, ok := strings.CutPrefix(pubvar.Name, prefix); ok {
				s.mark(name, found)
			}
		}
	}
	for _, line := range image.Lines() {
		s.mark(s.fakeName(line.File), found)
	}
	return nil
}

// scanSource marks in found each fake that an #include line of the source
// at file includes, leaving out includes inside block comments.
func (s *includeScanner) scanSource(file string, found map[string]bool) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	text := s.commentPattern.ReplaceAllString(string(data), "")
	for _, match := range s.includePattern.FindAllStringSubmatch(text, -1) {
		s.mark(s.fakeName(match[1]), found)
	}
	return nil
}

// mark records name, or the fake it is an alias of, in found when it is one of the fakes.
func (s *includeScanner) mark(name string, found map[string]bool) {
	if alias, ok := s.aliases[name]; ok {
		name = alias
	}
	if slices.Contains(s.fakes, name) {
		found[name] = true
	}
}

// fakeName returns the name of the fake that would stand in for the include
// named target, such as "tf2items" for <tf2items>, "tf2items.inc",
// "C:\...\include\tf2items.inc" or <sptest/tf2items>, and "ripext" for
// <ripext/json>.
func (s *includeScanner) fakeName(target string) string {
	target = strings.TrimSuffix(strings.ReplaceAll(strings.TrimSpace(target), `\`, "/"), ".inc")
	if rest, ok := strings.CutPrefix(target, "sptest/"); ok {
		return rest
	}
	for alias, fake := range s.aliases {
		if strings.Contains(alias, "/") && (target == alias || strings.HasSuffix(target, "/"+alias)) {
			return fake
		}
	}
	return path.Base(target)
}
