package filter

import "testing"

func TestParsePrecedence(t *testing.T) {
	for expr, want := range map[string]string{
		"a = 1 or b = 2 and c = 3": "[Func(or):[Func(=):Identity(a),Number(1)],[Func(and):[Func(=):Identity(b),Number(2)],[Func(=):Identity(c),Number(3)]]]",
		"a like 'x' and s & 2 > 0": "[Func(and):[Func(like):Identity(a),\"x\"],[Func(>):[Func(&):Identity(s),Number(2)],Number(0)]]",
	} {
		tree, err := Parse(expr)
		if err != nil {
			t.Fatal(err)
		}
		if got := tree.String(); got != "[Base():"+want+"]" {
			t.Errorf("%q parsed as %s", expr, got)
		}
	}
}
