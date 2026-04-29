package autoimport_test

import (
	"testing"

	"github.com/jevinskie/typescript-go/pkg/testutil/baseline"
)

func TestMain(m *testing.M) {
	defer baseline.Track()()
	m.Run()
}
