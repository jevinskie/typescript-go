package fourslash_test

import (
	"testing"

	"github.com/jevinskie/typescript-go/pkg/core"
	"github.com/jevinskie/typescript-go/pkg/fourslash"
	"github.com/jevinskie/typescript-go/pkg/ls/lsutil"
	"github.com/jevinskie/typescript-go/pkg/testutil"
)

func TestInlayHintsTupleTypeCrash(t *testing.T) {
	t.Parallel()

	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `function iterateTuples(tuples: [string][]): void {
  tuples.forEach((l) => {})
}`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyBaselineInlayHints(t, nil /*span*/, &lsutil.UserPreferences{
		InlayHints: lsutil.InlayHintsPreferences{
			IncludeInlayFunctionParameterTypeHints: core.TSTrue,
		},
	})
}
