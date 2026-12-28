package filter

import (
	"strings"
	"testing"
)

func TestParseLimits(t *testing.T) {
	for name, input := range map[string]string{
		"long": strings.Repeat("a", MaxLength+1),
		"deep": strings.Repeat("(", 500) + "1" + strings.Repeat(")", 500),
	} {
		if _, err := Parse(input); err == nil {
			t.Error(name, "filter accepted")
		}
	}
	long := "ownerid=1" + strings.Repeat(" or ownerid=1", 60)
	if _, err := Parse(long); err != nil {
		t.Error("ordinary long filter refused:", err)
	}
}
