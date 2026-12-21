package statestore

import (
	"testing"

	"github.com/ipfs/go-datastore"
	cbg "github.com/whyrusleeping/cbor-gen"
)

func TestStoredStateAfterEndReturnsErrorInsteadOfPanicking(t *testing.T) {
	ds := datastore.NewMapDatastore()
	st := New(ds)

	val := cbg.CborInt(42)
	if err := st.Begin(uint64(1), &val); err != nil {
		t.Fatalf("Begin failed: %v", err)
	}

	s := st.Get(uint64(1))
	if err := s.End(); err != nil {
		t.Fatalf("first End failed: %v", err)
	}

	if err := s.End(); err == nil {
		t.Fatal("expected error on second End, got nil")
	}

	var out cbg.CborInt
	if err := s.Get(&out); err == nil {
		t.Fatal("expected error on Get after End, got nil")
	}

	if err := s.Mutate(func(v *cbg.CborInt) error { return nil }); err == nil {
		t.Fatal("expected error on Mutate after End, got nil")
	}
}
