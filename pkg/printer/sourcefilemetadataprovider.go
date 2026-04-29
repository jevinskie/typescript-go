package printer

import (
	"github.com/jevinskie/typescript-go/pkg/ast"
	"github.com/jevinskie/typescript-go/pkg/tspath"
)

type SourceFileMetaDataProvider interface {
	GetSourceFileMetaData(path tspath.Path) *ast.SourceFileMetaData
}
