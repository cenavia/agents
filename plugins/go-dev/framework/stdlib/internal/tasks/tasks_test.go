package tasks

import "testing"

func TestStore(t *testing.T) {
	s := New()
	if _, err := s.Create(" "); err == nil {
		t.Fatal("expected validation error")
	}
	a, err := s.Create(" example ")
	if err != nil || a.Title != "example" || a.ID != 1 {
		t.Fatalf("unexpected: %v %v", a, err)
	}
	l := s.List()
	l[0].Title = "changed"
	if s.List()[0].Title != "example" {
		t.Fatal("aliased storage")
	}
}
