package standard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strings"
)

var expectedOutput = regexp.MustCompile(`(?i)^//\s*(?:unordered )?output:`)

func (r *repository) checkComments() error {
	for _, source := range r.sources {
		if err := r.checkFileComments(source); err != nil {
			return err
		}
	}

	return nil
}

func (r *repository) checkFileComments(source source) error {
	positions := token.NewFileSet()

	file, err := parser.ParseFile(
		positions, source.name, source.text, parser.ParseComments|parser.SkipObjectResolution,
	)
	if err != nil {
		return err
	}

	if source.isInternal() && strings.Contains(strings.TrimSpace(file.Doc.Text()), "\n") {
		r.reportf(source.name, positions.Position(file.Doc.Pos()).Line,
			"Say in one line what this package provides: only this repository reads it.")
	}

	documentation := source.documentation(file)

	for _, group := range file.Comments {
		if !slices.Contains(documentation, group) && !isDirective(group) &&
			!source.isExpectedOutput(group) {
			r.reportf(source.name, positions.Position(group.Pos()).Line,
				"Remove this comment, or say it in a name: only a package clause and the exported "+
					"names of a public package have one.")
		}
	}

	return nil
}

func (s source) isInternal() bool {
	return slices.Contains(strings.Split(s.name, "/"), internalFolder)
}

func (s source) documentation(file *ast.File) []*ast.CommentGroup {
	if s.isTest() || s.isInternal() || file.Name.Name == "main" {
		return []*ast.CommentGroup{file.Doc}
	}

	var documentation []*ast.CommentGroup

	keepExports(file)
	ast.Inspect(file, func(node ast.Node) bool {
		if group, ok := node.(*ast.CommentGroup); ok {
			documentation = append(documentation, group)
		}

		_, isBody := node.(*ast.BlockStmt)

		return !isBody
	})

	return documentation
}

func (s source) isExpectedOutput(group *ast.CommentGroup) bool {
	return s.isTest() && expectedOutput.MatchString(group.List[0].Text)
}

func isDirective(group *ast.CommentGroup) bool {
	return !slices.ContainsFunc(group.List, func(comment *ast.Comment) bool {
		_, ok := ast.ParseDirective(comment.Slash, comment.Text)

		return !ok
	})
}
