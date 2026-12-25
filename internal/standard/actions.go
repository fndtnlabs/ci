package standard

import (
	"io/fs"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v4"
)

const (
	workflowFiles = ".github/workflows/*.y*ml"
	localAction   = "./"
	sharedAction  = "fndtnlabs/ci/"
	imageAction   = "docker://"
)

var pinnedAction = regexp.MustCompile(`@(?:[0-9a-f]{40}|sha256:[0-9a-f]{64})$`)

type workflow struct {
	Jobs map[string]job `yaml:"jobs"`
}

type job struct {
	Uses  scalar `yaml:"uses"`
	With  inputs `yaml:"with"`
	Steps []step `yaml:"steps"`
}

type inputs struct {
	Fuzz scalar `yaml:"fuzz"`
}

type step struct {
	Uses scalar `yaml:"uses"`
}

type scalar struct {
	text string
	line int
}

func (s *scalar) UnmarshalYAML(node *yaml.Node) error {
	s.line = node.Line

	return node.Decode(&s.text)
}

func (r *repository) readWorkflow(name string) (workflow, error) {
	text, err := r.read(name)
	if err != nil {
		return workflow{}, err
	}

	var called workflow

	err = parseYAML(name, text, &called)

	return called, err
}

func (r *repository) checkActions() error {
	names, err := fs.Glob(r.files, workflowFiles)
	if err != nil {
		return err
	}

	for _, name := range names {
		if err := r.checkWorkflowActions(name); err != nil {
			return err
		}
	}

	return nil
}

func (r *repository) checkWorkflowActions(name string) error {
	called, err := r.readWorkflow(name)
	if err != nil {
		return err
	}

	for _, job := range called.Jobs {
		r.checkAction(name, job.Uses)

		for _, step := range job.Steps {
			r.checkAction(name, step.Uses)
		}
	}

	return nil
}

func (r *repository) checkAction(file string, uses scalar) {
	if uses.text == "" || strings.HasPrefix(uses.text, localAction) ||
		strings.HasPrefix(uses.text, sharedAction) || pinnedAction.MatchString(uses.text) {
		return
	}

	pin := "a commit, `@<40 hex digits>`"
	if strings.HasPrefix(uses.text, imageAction) {
		pin = "the digest of its image, `@sha256:<64 hex digits>`"
	}

	r.reportf(file, uses.line,
		"Pin `%s` to %s, with its version in a comment: a tag or a branch can move to other code.",
		uses.text, pin)
}
