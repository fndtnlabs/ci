package standard

import (
	"path"
	"slices"
	"strings"
)

func (r *repository) checkTestNames() error {
	kinds := []string{
		"bench",
		"conformance",
		"divergences",
		"example",
		"export",
		"fuzz",
		"golden",
		"invariants",
		"norace",
		"outline",
		"race",
		"scale",
		"shape",
	}

	for _, source := range r.sources {
		stem, isTest := strings.CutSuffix(source.name, testSuffix)
		if !isTest || r.exists(strings.TrimSuffix(stem, "_internal")+goSuffix) {
			continue
		}

		if kind, _, _ := strings.Cut(path.Base(stem), "_"); !slices.Contains(kinds, kind) {
			r.reportf(source.name, 0,
				"Name this test after a file beside it, or start its name with its kind: %s.",
				strings.Join(kinds, ", "))
		}
	}

	return nil
}
