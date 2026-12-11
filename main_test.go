package main

import "testing"

func TestGetenv(t *testing.T) {
	const key = "URL_SHORTENER_TEST_VALUE"

	t.Run("uses fallback when unset", func(t *testing.T) {
		t.Setenv(key, "")
		if got := getenv(key, "fallback"); got != "fallback" {
			t.Errorf("getenv() = %q, want fallback", got)
		}
	})

	t.Run("uses environment value", func(t *testing.T) {
		t.Setenv(key, "value")
		if got := getenv(key, "fallback"); got != "value" {
			t.Errorf("getenv() = %q, want value", got)
		}
	})
}
