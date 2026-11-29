package argweave_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/SR-G/argweave"
	"github.com/SR-G/argweave/preparse"
)

func TestChainPreParse(t *testing.T) {
	add := func(s string) argweave.PreParseFunc {
		return func(a []string) ([]string, error) { return append(a, s), nil }
	}
	got, err := argweave.ChainPreParse(add("a"), nil, preparse.LegacyFlags, add("b"))([]string{"-long"})
	if err != nil || !reflect.DeepEqual(got, []string{"--long", "a", "b"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	boom := errors.New("boom")
	failing := func([]string) ([]string, error) { return nil, boom }
	if _, err := argweave.ChainPreParse(failing, add("a"))(nil); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
}

func TestChainHooks(t *testing.T) {
	var order []string
	rec := func(s string, err error) argweave.HookFunc {
		return func(interface{}) error { order = append(order, s); return err }
	}
	boom := errors.New("boom")
	err := argweave.ChainHooks(rec("a", nil), nil, rec("b", boom), rec("c", nil))(nil)
	if !errors.Is(err, boom) || !reflect.DeepEqual(order, []string{"a", "b"}) {
		t.Fatalf("got %v, order %v", err, order)
	}
}

func TestChainValidators(t *testing.T) {
	e1, e2 := errors.New("e1"), errors.New("e2")
	v := func(errs ...error) argweave.ValidateFunc {
		return func(interface{}) []error { return errs }
	}
	got := argweave.ChainValidators(v(e1), nil, v(), v(e2))(nil)
	if !reflect.DeepEqual(got, []error{e1, e2}) {
		t.Fatalf("got %v", got)
	}
}
