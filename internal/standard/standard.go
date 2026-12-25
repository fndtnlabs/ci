// Package standard checks what golangci-lint cannot see of the standard of fndtn's Go repositories.
package standard

import (
	"cmp"
	"fmt"
	"io/fs"
	"slices"
)

type Problem struct {
	File    string
	Line    int
	Message string
}

func (p Problem) String() string {
	if p.Line == 0 {
		return p.File + ": " + p.Message
	}

	return fmt.Sprintf("%s:%d: %s", p.File, p.Line, p.Message)
}

func Check(files fs.FS) ([]Problem, error) {
	r, err := open(files)
	if err != nil {
		return nil, err
	}

	for _, check := range []func() error{
		r.checkModule,
		r.checkRootFiles,
		r.checkRelease,
		r.checkFuzz,
		r.checkActions,
		r.checkTools,
		r.checkInstructions,
		r.checkReadme,
		r.checkLayers,
		r.checkApplication,
		r.checkParser,
		r.checkComments,
		r.checkTestNames,
		r.checkSuites,
	} {
		if err := check(); err != nil {
			return nil, err
		}
	}

	slices.SortStableFunc(r.problems, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})

	return slices.Compact(r.problems), nil
}
