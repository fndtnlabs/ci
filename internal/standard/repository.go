package standard

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
	"golang.org/x/mod/modfile"
)

const (
	goSuffix   = ".go"
	testSuffix = "_test.go"
)

type kind int

const (
	library kind = iota
	application
	sharedFiles
)

type repository struct {
	files    fs.FS
	name     string
	kind     kind
	module   *modfile.File
	sources  []source
	problems []Problem
}

type source struct {
	name string
	text []byte
}

func open(files fs.FS) (*repository, error) {
	text, err := fs.ReadFile(files, moduleFile)
	if err != nil {
		return nil, err
	}

	module, err := modfile.Parse(moduleFile, text, nil)
	if err != nil {
		return nil, err
	}

	if module.Module == nil {
		return nil, errors.New("go.mod names no module")
	}

	r := &repository{files: files, name: path.Base(module.Module.Mod.Path), module: module}

	switch {
	case r.exists(path.Join(programsFolder, "standard")):
		r.kind = sharedFiles
	case r.exists(commandFolder) || r.exists(programsFolder):
		r.kind = application
	default:
		r.kind = library
	}

	if err := r.readSources(); err != nil {
		return nil, err
	}

	return r, nil
}

func (r *repository) readSources() error {
	return fs.WalkDir(r.files, ".", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case entry.IsDir() && r.isIgnored(name):
			return fs.SkipDir
		case entry.IsDir() || path.Ext(name) != goSuffix || isHidden(name):
			return nil
		}

		text, err := fs.ReadFile(r.files, name)
		if err != nil {
			return err
		}

		header, err := parser.ParseFile(
			token.NewFileSet(), name, text, parser.PackageClauseOnly|parser.ParseComments,
		)
		if err != nil {
			return err
		}

		if !ast.IsGenerated(header) {
			r.sources = append(r.sources, source{name: name, text: text})
		}

		return nil
	})
}

func (r *repository) isIgnored(folder string) bool {
	if folder == "." {
		return false
	}

	return isHidden(folder) || path.Base(folder) == "testdata" ||
		slices.ContainsFunc(r.module.Ignore, func(ignored *modfile.Ignore) bool {
			name, isRooted := strings.CutPrefix(ignored.Path, "./")

			return folder == name || !isRooted && strings.HasSuffix(folder, "/"+name)
		})
}

func isHidden(name string) bool {
	return strings.HasPrefix(path.Base(name), ".") || strings.HasPrefix(path.Base(name), "_")
}

func (r *repository) read(name string) (string, error) {
	text, err := fs.ReadFile(r.files, name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}

	return string(text), err
}

func parseYAML(name, text string, config any) error {
	if err := yaml.Unmarshal([]byte(text), config); err != nil {
		return fmt.Errorf("parse %s: %w", name, err)
	}

	return nil
}

func (r *repository) isParser() bool {
	return r.kind == library && r.exists("dialect.go")
}

func (r *repository) exists(name string) bool {
	_, err := fs.Stat(r.files, name)

	return err == nil
}

func (r *repository) reportf(file string, line int, format string, args ...any) {
	r.problems = append(r.problems, Problem{
		File:    file,
		Line:    line,
		Message: fmt.Sprintf(format, args...),
	})
}

func (s source) isTest() bool {
	return strings.HasSuffix(s.name, testSuffix)
}
