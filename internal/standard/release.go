package standard

import (
	"regexp"
	"strings"
)

const lineEnd = `(?: +(?:#.*)?)?$`

var (
	includedTasks = regexp.MustCompile(
		`(?m)^ +taskfile: (?:https://raw\.githubusercontent\.com/fndtnlabs/ci/` +
			`(v\d+\.\d+\.\d+)/go\.yml|\./go\.yml)` + lineEnd,
	)
	calledWorkflow = regexp.MustCompile(
		`(?m)^ +uses: (?:fndtnlabs/ci/\.github/workflows/go\.yml@(\S+)|` +
			`\./\.github/workflows/go\.yml)` + lineEnd,
	)
	libraryInput = regexp.MustCompile(`(?m)^ +library: true` + lineEnd)
)

type reference struct {
	release string
	line    int
}

func (r *repository) checkRelease() error {
	tasks, err := r.read(taskFile)
	if err != nil {
		return err
	}

	workflow, err := r.read(workflowFile)
	if err != nil {
		return err
	}

	r.checkTasks(tasks)
	r.checkWorkflow(workflow)

	included, isIncluded := r.referenceIn(tasks, includedTasks)
	called, isCalled := r.referenceIn(workflow, calledWorkflow)

	if isIncluded && isCalled && included.release != called.release {
		r.reportf(workflowFile, called.line,
			"The workflow calls %s and %s includes %s: name the same release in both.",
			called.release, taskFile, included.release)
	}

	return nil
}

func (r *repository) checkTasks(tasks string) {
	if tasks == "" {
		return
	}

	if _, isIncluded := r.referenceIn(tasks, includedTasks); !isIncluded {
		r.reportf(taskFile, 0, "Include the shared tasks of a release: "+
			"`taskfile: https://raw.githubusercontent.com/fndtnlabs/ci/v<version>/go.yml`.")
	}

	if before, _, found := strings.Cut(tasks, "GOWORK"); found {
		r.reportf(taskFile, lineAt(before),
			"Leave GOWORK out: the shared tasks turn the workspace off, and a shell that sets "+
				"GOWORK turns it on.")
	}
}

func (r *repository) checkWorkflow(workflow string) {
	if workflow == "" {
		return
	}

	if _, isCalled := r.referenceIn(workflow, calledWorkflow); !isCalled {
		r.reportf(workflowFile, 0, "Call the shared workflow at the tag of a release: "+
			"`uses: fndtnlabs/ci/.github/workflows/go.yml@v<version>`.")

		return
	}

	switch passed := libraryInput.MatchString(workflow); {
	case r.kind == library && !passed:
		r.reportf(workflowFile, 0, "Pass `library: true` to the shared workflow, which then tests "+
			"a library on the current Go release too.")
	case r.kind != library && passed:
		r.reportf(workflowFile, 0, "Leave `library: true` out: a program is tested on the Go "+
			"release that builds it.")
	}
}

func (r *repository) referenceIn(text string, pattern *regexp.Regexp) (reference, bool) {
	match := pattern.FindStringSubmatchIndex(text)
	if match == nil {
		return reference{}, false
	}

	line := lineAt(text[:match[0]])
	if match[2] < 0 {
		return reference{release: "the local go.yml", line: line}, r.kind == sharedFiles
	}

	return reference{release: text[match[2]:match[3]], line: line}, true
}

func lineAt(before string) int {
	return strings.Count(before, "\n") + 1
}
