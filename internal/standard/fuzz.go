package standard

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	fuzzFunction   = regexp.MustCompile(`(?m)^func (Fuzz\w*)\(\w+ \*testing\.F\)`)
	sharedWorkflow = regexp.MustCompile(
		`^(?:fndtnlabs/ci/\.github/workflows/go\.yml@.+|\./\.github/workflows/go\.yml)$`,
	)
)

type fuzzTarget struct {
	Package string `json:"package"`
	Target  string `json:"target"`
}

func (t fuzzTarget) String() string {
	return fmt.Sprintf(`{"package": %q, "target": %q}`, t.Package, t.Target)
}

func (r *repository) checkFuzz() error {
	called, err := r.readWorkflow(workflowFile)
	if err != nil {
		return err
	}

	for _, name := range slices.Sorted(maps.Keys(called.Jobs)) {
		if job := called.Jobs[name]; sharedWorkflow.MatchString(job.Uses.text) {
			return r.checkFuzzInput(job.With.Fuzz)
		}
	}

	return nil
}

func (r *repository) checkFuzzInput(input scalar) error {
	targets := r.fuzzTargets()

	if input.text == "" {
		r.reportMissingFuzzInput(targets)

		return nil
	}

	var listed []fuzzTarget

	if err := json.Unmarshal([]byte(input.text), &listed); err != nil {
		return fmt.Errorf("parse the fuzz input of %s: %w", workflowFile, err)
	}

	for _, target := range targets {
		if !slices.Contains(listed, target) {
			r.reportf(workflowFile, input.line,
				"List this target in `fuzz`, or the weekly run leaves it out: `%s`.", target)
		}
	}

	return nil
}

func (r *repository) reportMissingFuzzInput(targets []fuzzTarget) {
	if len(targets) == 0 && r.isParser() {
		targets = []fuzzTarget{{Package: ".", Target: "FuzzParse"}}
	}

	if len(targets) == 0 {
		return
	}

	list := make([]string, 0, len(targets))
	for _, target := range targets {
		list = append(list, target.String())
	}

	r.reportf(workflowFile, 0, "Pass the fuzz targets to the shared workflow, which runs them "+
		"weekly: `fuzz: '[%s]'`.", strings.Join(list, ", "))
}

func (r *repository) fuzzTargets() []fuzzTarget {
	var targets []fuzzTarget

	for _, source := range r.sources {
		if !source.isTest() {
			continue
		}

		folder := path.Dir(source.name)
		if folder != "." {
			folder = "./" + folder
		}

		for _, match := range fuzzFunction.FindAllSubmatch(source.text, -1) {
			targets = append(targets, fuzzTarget{Package: folder, Target: string(match[1])})
		}
	}

	return targets
}
