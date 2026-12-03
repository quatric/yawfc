//go:build integration

// Package tests holds the integration tests that run against the local Postgres from config.xml.
// Run them from the repository root:  WWFC_SAKE_TEST=1 go test -tags integration ./tests -v
package tests

import (
	"os"
	"testing"
)

// The server reads config.xml and game_list.tsv from the working directory, which is the repository root.
func TestMain(m *testing.M) {
	if err := os.Chdir(".."); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
