package greeting

import "testing"

func TestGreet(t *testing.T) {
	got := Greet("Gustavo")
	want := "Hello, Gustavo"

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
