package assert

import "testing"

func TestThatPass(t *testing.T) {
	That(true, "should not panic")
}

func TestThatPanic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("That(false) did not panic")
		}
	}()
	That(false, "broken invariant")
}
