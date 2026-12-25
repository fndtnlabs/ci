package standard

import (
	"slices"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

const (
	moduleFile = "go.mod"
	owned      = "github.com/fndtnlabs/"
	currentGo  = "1.27.0"
	oldestGo   = "1.26.0"
)

func (r *repository) checkModule() error {
	if r.kind == library {
		r.checkLibraryModule()
	} else {
		r.checkProgramModule()
	}

	for _, required := range r.module.Require {
		if strings.HasPrefix(required.Mod.Path, owned) &&
			module.IsPseudoVersion(required.Mod.Version) {
			r.reportf(moduleFile, required.Syntax.Start.Line,
				"Pin %s by the tag of a release, not by a commit.", required.Mod.Path)
		}
	}

	return nil
}

func (r *repository) checkLibraryModule() {
	if !saysGo(r.module, oldestGo, currentGo) {
		r.reportf(moduleFile, 0,
			"A library says `go %s`, or `go %s` when it needs an API of that release.",
			oldestGo, currentGo)
	}

	for _, required := range r.module.Require {
		r.reportf(moduleFile, required.Syntax.Start.Line,
			"Do without %s: whoever imports a library takes over each module it requires.",
			required.Mod.Path)
	}

	if r.module.Toolchain != nil {
		r.reportf(moduleFile, r.module.Toolchain.Syntax.Start.Line,
			"Remove the `toolchain` line: CI would test a library on it and not on its `go` line.")
	}
}

func (r *repository) checkProgramModule() {
	if !saysGo(r.module, currentGo) {
		r.reportf(moduleFile, 0, "A repository with a program says `go %s`.", currentGo)
	}

	if r.module.Toolchain == nil {
		r.reportf(moduleFile, 0,
			"Add a `toolchain` line with the Go release that builds the program.")
	}
}

func saysGo(file *modfile.File, versions ...string) bool {
	return file.Go != nil && slices.Contains(versions, file.Go.Version)
}
