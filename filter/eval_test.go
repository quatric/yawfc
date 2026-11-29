package filter

import "testing"

// Malformed filters from untrusted clients must return an error, never panic.
func TestEvalDoesNotPanic(t *testing.T) {
	inputs := []string{
		"a = b", "1 << -1", "1 >> -1", "x like '[' ", "((", "1 = ", "abc", "1 << 99999",
		"a / 0", "a % 0", "'x' = 5",
	}
	ctx := map[string]string{"a": "notanumber", "b": ""}
	for _, in := range inputs {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%q panicked: %v", in, r)
				}
			}()
			root, err := Parse(in)
			if err != nil {
				return
			}
			_, _ = Eval(root, ctx, "game")
		}()
	}
}
