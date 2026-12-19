package database

import "testing"

func TestParseConfigSelectsServiceDatabase(t *testing.T) {
	cfg, err := parseConfig("postgres://nexus:secret@localhost:5432/shared?sslmode=disable", "nexus_auth")
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.ConnConfig.Database; got != "nexus_auth" {
		t.Fatalf("database = %q, want %q", got, "nexus_auth")
	}
	if got := cfg.ConnConfig.Host; got != "localhost" {
		t.Fatalf("host = %q, want localhost", got)
	}
}
