package standard

import (
	"embed"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

const copiedFrom = "forma"

//go:embed parser/*.txt
var parserFiles embed.FS

var copiedName = regexp.MustCompile(`\b` + copiedFrom + `(_test)?\b`)

func (r *repository) checkParser() error {
	if !r.isParser() {
		return nil
	}

	copies, err := fs.Glob(parserFiles, "parser/*.txt")
	if err != nil {
		return err
	}

	for _, copied := range copies {
		text, err := fs.ReadFile(parserFiles, copied)
		if err != nil {
			return err
		}

		name := strings.TrimSuffix(path.Base(copied), ".txt")

		if err := r.checkParserFile(name, string(text)); err != nil {
			return err
		}
	}

	return nil
}

func (r *repository) checkParserFile(name, copied string) error {
	text, err := r.read(name)
	if err != nil {
		return err
	}

	if text == "" {
		r.reportf(name, 0, "Add this file, which every parser has: copy it from "+
			"internal/standard/parser of ci and put the parser's name in place of `%s`.", copiedFrom)

		return nil
	}

	expected := copiedName.ReplaceAllString(copied, r.name+"${1}")

	if line := firstDifference(text, expected); line > 0 {
		r.reportf(
			name,
			line,
			"Take the text in internal/standard/parser of ci, or change it there "+
				"first: every parser has this file, the same but for the parser's name.",
		)
	}

	return nil
}

func firstDifference(text, expected string) int {
	if text == expected {
		return 0
	}

	i := 0
	for i < min(len(text), len(expected)) && text[i] == expected[i] {
		i++
	}

	return lineAt(text[:i])
}
