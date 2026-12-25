package standard

import (
	"io/fs"
	"path"
	"slices"
	"strings"
)

const (
	instructionsFile = "AGENTS.md"
	noticeFile       = "NOTICE.md"
	readmeFile       = "README.md"
	localLintFile    = ".golangci.local.yml"
	taskFile         = "Taskfile.yml"
	workflowFile     = ".github/workflows/ci.yml"
)

func (r *repository) checkRootFiles() error {
	ignored := []string{"/.task/", ".DS_Store"}
	if r.kind == application {
		ignored = append(ignored, "/dist/")
	}

	for name, lines := range map[string][]string{
		".gitattributes": {".golangci.yml linguist-generated=true"},
		".gitignore":     ignored,
		".golangci.yml":  nil,
		"LICENSE":        nil,
		instructionsFile: nil,
		localLintFile:    nil,
		readmeFile:       nil,
		taskFile:         nil,
		workflowFile:     nil,
	} {
		if err := r.checkRootFile(name, lines); err != nil {
			return err
		}
	}

	return r.checkRootDocuments()
}

func (r *repository) checkRootFile(name string, lines []string) error {
	text, err := r.read(name)
	if err != nil {
		return err
	}

	if text == "" {
		r.reportf(name, 0, "Add this file: every repository has it.")

		return nil
	}

	for _, line := range lines {
		if !slices.Contains(strings.Split(text, "\n"), line) {
			r.reportf(name, 0, "Add the line `%s`.", line)
		}
	}

	return nil
}

func (r *repository) checkRootDocuments() error {
	entries, err := fs.ReadDir(r.files, ".")
	if err != nil {
		return err
	}

	for _, entry := range entries {
		name := entry.Name()
		if path.Ext(name) == ".md" &&
			!slices.Contains([]string{instructionsFile, noticeFile, readmeFile}, name) {
			r.reportf(name, 0, "Move this text to %s, %s or %s, the only Markdown of the root.",
				instructionsFile, readmeFile, noticeFile)
		}
	}

	return nil
}
