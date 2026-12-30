package main

import "testing"

func TestDefaultVersion(t *testing.T) {
	if defaultVersion != "0.1.0-beta.2" {
		t.Fatalf("unexpected release default %q", defaultVersion)
	}
}

func TestBetaVersion(t *testing.T) {
	for _, v := range []string{"0.1.0", "0.1.0-beta.1", "0.1.0-beta.12"} {
		if !releaseVersion.MatchString(v) {
			t.Errorf("rejected %q", v)
		}
	}
	for _, v := range []string{"0.1.0-beta.0", "0.1.0-beta.01", "0.1.0-beta.", "v0.1.0-beta.1", "0.1.0-beta.1 -X bad", "../0.1.0-beta.1"} {
		if releaseVersion.MatchString(v) {
			t.Errorf("accepted %q", v)
		}
	}
}
