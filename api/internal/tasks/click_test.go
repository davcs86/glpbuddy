package tasks

import "testing"

func TestHomeIsTheSubjectsOrigin(t *testing.T) {
	for _, subject := range []string{"https://glpbuddy.example", "https://glpbuddy.example/", "https://glpbuddy.example/app"} {
		if got := home(subject); got != "https://glpbuddy.example/" {
			t.Errorf("home(%q) = %q, want https://glpbuddy.example/", subject, got)
		}
	}
	if got := home("https://glpbuddy.example:8443/app"); got != "https://glpbuddy.example:8443/" {
		t.Errorf("with a port: %q", got)
	}
}
