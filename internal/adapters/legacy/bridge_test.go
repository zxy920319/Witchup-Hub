package legacy

import (
	"errors"
	"testing"

	"github.com/zxy920319/WuMode-Hub/internal/core/recovery"
)

func TestBoundedOutput(t *testing.T) {
	w := boundedOutput{limit: 3}
	if n, err := w.Write([]byte("abc")); err != nil || n != 3 {
		t.Fatal(n, err)
	}
	if _, err := w.Write([]byte("x")); !errors.Is(err, recovery.ErrLimit) || !w.exceeded || w.buf.Len() != 3 {
		t.Fatal(err)
	}
}
func TestMissingRuntime(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	b := Bridge{Checkout: t.TempDir()}
	if err := b.Validate([]byte("{}")); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}
