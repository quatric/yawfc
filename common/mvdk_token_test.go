package common

import "testing"

func TestMvdkActionToken(t *testing.T) {
	tok := MvdkActionToken("secret", "remove", "playgroundds", 42)
	if !MvdkActionTokenValid("secret", "remove", "playgroundds", 42, tok) {
		t.Fatal("a token must validate for what it signed")
	}
	for name, ok := range map[string]bool{
		"other action": MvdkActionTokenValid("secret", "dismiss", "playgroundds", 42, tok),
		"other level":  MvdkActionTokenValid("secret", "remove", "playgroundds", 43, tok),
		"other game":   MvdkActionTokenValid("secret", "remove", "mmvdkds", 42, tok),
		"other secret": MvdkActionTokenValid("other", "remove", "playgroundds", 42, tok),
		"empty secret": MvdkActionTokenValid("", "remove", "playgroundds", 42, MvdkActionToken("", "remove", "playgroundds", 42)),
		"empty token":  MvdkActionTokenValid("secret", "remove", "playgroundds", 42, ""),
	} {
		if ok {
			t.Errorf("%s must not validate", name)
		}
	}
}
