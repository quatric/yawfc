package gamestats

import "testing"

func TestStubRoutes(t *testing.T) {
	total := 0
	for family, routes := range stubFamilies {
		total += len(routes)
		game := "syachi2ds"
		if family == "Mystery Dungeon" {
			game = "pokedungeonds"
		}
		for _, route := range routes {
			if got := stubFamily(game, route); got != family {
				t.Errorf("%s: family %q, want %q", route, got, family)
			}
		}
	}
	if total != 20+15+24+5+1+1 {
		t.Errorf("%d stub routes", total)
	}
	if stubFamily("tetrisds", "/nope.asp") != "" {
		t.Error("unknown path reported as known")
	}
}
