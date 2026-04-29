package fourslash_test

import (
	"testing"

	"github.com/jevinskie/typescript-go/pkg/fourslash"
	. "github.com/jevinskie/typescript-go/pkg/fourslash/tests/util"
	"github.com/jevinskie/typescript-go/pkg/ls/lsutil"
	"github.com/jevinskie/typescript-go/pkg/lsp/lsproto"
	"github.com/jevinskie/typescript-go/pkg/testutil"
)

func TestCompletionImportModuleSpecifierEndingDts(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `//@Filename:test.d.ts
 export declare class Test {}
//@Filename:module.ts
import { Test } from ".//**/"`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyCompletions(t, "", &fourslash.CompletionsExpectedList{
		IsIncomplete: false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &[]string{},
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Includes: []fourslash.CompletionsExpectedItem{
				&lsproto.CompletionItem{
					Label:  "test.js",
					Detail: new("test.js"),
				},
			},
		},
		UserPreferences: &lsutil.UserPreferences{ImportModuleSpecifierEnding: "js"},
	})
	f.VerifyCompletions(t, "", &fourslash.CompletionsExpectedList{
		IsIncomplete: false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &[]string{},
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Includes: []fourslash.CompletionsExpectedItem{
				&lsproto.CompletionItem{
					Label:  "test",
					Detail: new("test.d.ts"),
				},
			},
		},
		UserPreferences: &lsutil.UserPreferences{ImportModuleSpecifierEnding: "index"},
	})
}
