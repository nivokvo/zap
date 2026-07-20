package zap

import "testing"

func TestAddCallerSkipAccumulates(t *testing.T) {
	logger := New()

	got := logger.WithOptions(AddCallerSkip(1)).WithOptions(AddCallerSkip(1)).CallerSkip()
	want := 2
	if got != want {
		t.Errorf("chained AddCallerSkip: got %d, want %d", got, want)
	}
}

func TestAddCallerSkipSingle(t *testing.T) {
	logger := New()
	got := logger.WithOptions(AddCallerSkip(3)).CallerSkip()
	want := 3
	if got != want {
		t.Errorf("single AddCallerSkip: got %d, want %d", got, want)
	}
}

func TestNoOptionsPreservesZero(t *testing.T) {
	logger := New()
	got := logger.CallerSkip()
	want := 0
	if got != want {
		t.Errorf("default callerSkip: got %d, want %d", got, want)
	}
}

func TestWithOptionsReturnsNewLogger(t *testing.T) {
	original := New()
	modified := original.WithOptions(AddCallerSkip(1))
	if original.CallerSkip() == modified.CallerSkip() {
		t.Error("WithOptions must return a new Logger, not mutate the original")
	}
}

func TestTripleChain(t *testing.T) {
	logger := New()
	got := logger.
		WithOptions(AddCallerSkip(1)).
		WithOptions(AddCallerSkip(2)).
		WithOptions(AddCallerSkip(3)).
		CallerSkip()
	want := 6
	if got != want {
		t.Errorf("triple chain: got %d, want %d", got, want)
	}
}
