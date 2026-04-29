package sourcemap

import "github.com/jevinskie/typescript-go/pkg/core"

type Source interface {
	Text() string
	FileName() string
	ECMALineMap() []core.TextPos
}
