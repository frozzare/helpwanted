package search

import "testing"

func TestQueryDefaults(t *testing.T) {
	s := NewSearch(&Options{Labels: "help wanted"})

	got := s.Query()
	want := `state:open type:issue label:"help wanted"`

	if got != want {
		t.Fatalf("Query() = %q, want %q", got, want)
	}
}

func TestQueryWithLanguagesAndLabels(t *testing.T) {
	s := NewSearch(&Options{
		Labels: "help wanted, good first issue",
		Lang:   "Go, JavaScript",
	})

	got := s.Query()
	want := `state:open type:issue language:"go" language:"javascript" label:"help wanted" label:"good first issue"`

	if got != want {
		t.Fatalf("Query() = %q, want %q", got, want)
	}
}

func TestQueryIgnoresEmptyValues(t *testing.T) {
	s := NewSearch(&Options{Labels: "", Lang: " , "})

	got := s.Query()
	want := "state:open type:issue"

	if got != want {
		t.Fatalf("Query() = %q, want %q", got, want)
	}
}
