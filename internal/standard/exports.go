package standard

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

func keepExports(file *ast.File) {
	ast.FileExports(file)

	file.Decls = slices.DeleteFunc(file.Decls, func(declaration ast.Decl) bool {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv == nil {
			return false
		}

		receiver := types.ExprString(function.Recv.List[0].Type)

		return !ast.IsExported(strings.TrimPrefix(receiver, "*"))
	})
}
