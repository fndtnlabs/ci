package standard

import (
	"errors"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

const (
	suitesFolder = "testdata/conformance"
	suitePrefix  = "conformance_"
)

var (
	suiteName     = regexp.MustCompile(`^[a-z][a-z0-9]*$`)
	suiteFunction = regexp.MustCompile(`(?m)^func TestConformance(\w*)\(\w+ \*testing\.T\)`)
)

func (r *repository) checkSuites() error {
	for _, source := range r.sources {
		stem, isTest := strings.CutSuffix(path.Base(source.name), testSuffix)

		suite, isConformance := strings.CutPrefix(stem, suitePrefix)
		if !isTest || !isConformance {
			continue
		}

		switch suites := path.Join(path.Dir(source.name), suitesFolder); {
		case !r.exists(path.Join(suites, suite)):
			r.reportf(
				source.name,
				0,
				"Name this test after its suite, a folder of %s: conformance_<suite>_test.go.",
				suites,
			)
		case !source.runsSuite(suite):
			r.reportf(source.name, 0, "Name the test of this suite `TestConformance<Suite>`, with "+
				"any capitals: its folder, its file and its test have one name.")
		}
	}

	return r.checkSuiteFolders()
}

func (s source) runsSuite(suite string) bool {
	tests := suiteFunction.FindAllSubmatch(s.text, -1)

	return slices.ContainsFunc(tests, func(test [][]byte) bool {
		return strings.EqualFold(string(test[1]), suite)
	})
}

func (r *repository) checkSuiteFolders() error {
	folders := make([]string, 0, len(r.sources))
	for _, source := range r.sources {
		folders = append(folders, path.Dir(source.name))
	}

	slices.Sort(folders)

	for _, folder := range slices.Compact(folders) {
		suites, err := fs.ReadDir(r.files, path.Join(folder, suitesFolder))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}

		for _, suite := range suites {
			r.checkSuite(folder, suite)
		}
	}

	return nil
}

func (r *repository) checkSuite(folder string, suite fs.DirEntry) {
	if !suite.IsDir() || suite.Name() == "node_modules" {
		return
	}

	test := path.Join(folder, suitePrefix+suite.Name()+testSuffix)

	switch {
	case !suiteName.MatchString(suite.Name()):
		r.reportf(path.Join(folder, suitesFolder, suite.Name()), 0,
			"Give this suite a folder named with one lower-case word.")
	case !r.exists(test):
		r.reportf(path.Join(folder, suitesFolder, suite.Name()), 0, "Run this suite in %s.", test)
	}
}
