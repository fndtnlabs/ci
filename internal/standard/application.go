package standard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path"
	"regexp"
	"strings"
)

const (
	programsFolder = "cmd"
	commandFolder  = "command"
	rootCommand    = commandFolder + "/command.go"
)

var program = regexp.MustCompile(
	`^(?://.*\n)*package main\n\nimport \([^)]*\)\n\n` +
		`func main\(\) \{\n\tos\.Exit\(cli\.Main\(command\.New\(\)\)\)\n\}\n$`,
)

func (r *repository) checkApplication() error {
	if r.kind != application {
		return nil
	}

	main := path.Join(programsFolder, r.name, "main.go")

	for _, required := range []string{main, rootCommand} {
		if !r.exists(required) {
			r.reportf(required, 0, "Add this file: every application has it.")
		}
	}

	for _, source := range r.sources {
		if err := r.checkApplicationFile(source, main); err != nil {
			return err
		}
	}

	return nil
}

func (r *repository) checkApplicationFile(file source, main string) error {
	folder, _, _ := strings.Cut(file.name, "/")

	switch {
	case file.name == main:
		r.checkProgram(file)
	case folder == programsFolder:
		r.reportf(file.name, 0,
			"Move this file: %s holds only %s, commands live in %s and what a task runs in tools.",
			programsFolder, main, commandFolder)
	case folder == commandFolder && path.Dir(file.name) != commandFolder:
		r.reportf(file.name, 0,
			"Move this package to %s: %s holds one package, what people and agents see.",
			internalFolder, commandFolder)
	case folder == commandFolder && !file.isTest():
		return r.checkCommandFile(file)
	}

	return nil
}

func (r *repository) checkProgram(main source) {
	if !program.Match(main.text) {
		r.reportf(main.name, 0, "Leave only `os.Exit(cli.Main(command.New()))` here and move the "+
			"rest to %s.", commandFolder)
	}
}

func (r *repository) checkCommandFile(file source) error {
	positions := token.NewFileSet()

	syntax, err := parser.ParseFile(positions, file.name, file.text, parser.SkipObjectResolution)
	if err != nil {
		return err
	}

	stem := strings.TrimSuffix(path.Base(file.name), goSuffix)
	constructor := "new" + strings.NewReplacer("-", "", "_", "").Replace(stem)

	if file.name == rootCommand {
		constructor = "New"
	}

	isTested := r.exists(path.Join(commandFolder, stem+testSuffix))

	for _, declaration := range syntax.Decls {
		name, ok := constructorOf(declaration)
		if !ok {
			continue
		}

		line := positions.Position(declaration.Pos()).Line

		switch {
		case !strings.EqualFold(name, constructor):
			r.reportf(file.name, line,
				"Move `%s` to a file named after its command: one file declares one command.", name)
		case !isTested:
			r.reportf(file.name, line, "Test this command in %s%s.", stem, testSuffix)
		}
	}

	r.checkExports(file.name, syntax, positions)

	return nil
}

func constructorOf(declaration ast.Decl) (string, bool) {
	function, ok := declaration.(*ast.FuncDecl)
	if !ok || function.Recv != nil || function.Type.Results.NumFields() != 1 {
		return "", false
	}

	return function.Name.Name,
		types.ExprString(function.Type.Results.List[0].Type) == "*cli.Command"
}

func (r *repository) checkExports(name string, syntax *ast.File, positions *token.FileSet) {
	keepExports(syntax)

	for _, declaration := range syntax.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && function.Name.Name == "New" && name == rootCommand {
			continue
		}

		r.reportf(name, positions.Position(declaration.Pos()).Line,
			"Start this name with a small letter, or move it to %s: %s exports only `New`.",
			internalFolder, commandFolder)
	}
}
