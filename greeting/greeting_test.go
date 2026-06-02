package greeting

import "testing"

func TestGreeting(t *testing.T) {
	got := Greeting("Gustavo")
	want := "Hello, Gustavo"

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
