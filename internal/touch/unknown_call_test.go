package touch

import (
	"strings"
	"testing"

	"bellcast/internal/library"
	"bellcast/internal/method"
)

// TestACallTheMethodDoesNotCarry covers asking for a call that is not there. The
// calls a method carries are a convention of that method and are not derivable
// from its notation, so a method may perfectly well carry none: a principle has no
// standard call, and a method typed in by hand has whatever the person typing it
// said and nothing else. A method that does carry calls need not carry every
// letter either.
//
// So asking for a bob on such a method is an ordinary mistake to make, and the
// answer is to say which calls the method does carry, not to fall over.
func TestACallTheMethodDoesNotCarry(t *testing.T) {
	original, err := library.Load("original4")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if original.HasCalls() {
		t.Fatalf("Original Minimus is a principle and carries no call")
	}

	_, err = Build(original, "b")
	if err == nil {
		t.Fatalf("a bob was rung on a method that carries none")
	}
	for _, want := range []string{"original4", "no call b", "(none)"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%v, want it to mention %q", err, want)
		}
	}
	// The plain course of the same method rings perfectly well: it needs no call.
	plain, err := Build(original, "pppp")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if plain.Length() != 8 || !plain.ComesRound() {
		t.Fatalf("%d rows, comes round=%v", plain.Length(), plain.ComesRound())
	}
	if _, err := PlainCourse(original); err != nil {
		t.Fatalf("PlainCourse: %v", err)
	}

	// A method typed in by hand carries no call either.
	typed, err := method.New("(typed in)", "6 bells", 6, "&-16-16-16,12", nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := Build(typed, "b"); err == nil ||
		!strings.Contains(err.Error(), "no call b") {
		t.Fatalf("a bob on a typed-in method gave %v", err)
	}
	if course, err := PlainCourse(typed); err != nil || course.Length() != 60 {
		t.Fatalf("the typed-in plain course gave %v rows err=%v", course, err)
	}

	// A method that carries some calls does not carry all of them, and the complaint
	// lists the ones it has.
	minimus, err := library.Load("plainbob4")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if minimus.Call('s') != nil {
		t.Fatalf("Plain Bob Minimus carries no single")
	}
	_, err = Build(minimus, "ps")
	if err == nil {
		t.Fatalf("a single was rung on Plain Bob Minimus")
	}
	for _, want := range []string{"no call s", "the calls it carries are b"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%v, want it to mention %q", err, want)
		}
	}
	// Its bob rings, so it is the letter and not the method that was refused.
	bobbed, err := Build(minimus, "pb")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if bobbed.Leads() != 2 {
		t.Fatalf("%d leads", bobbed.Leads())
	}

	// A letter that is no call at all is refused the same way, on any method, and
	// wherever in the touch it appears.
	minor, err := library.Load("plainbob6")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	for _, called := range []string{"z", "pz", "bpz", "ppbppz", "q"} {
		if _, err := Build(minor, called); err == nil {
			t.Fatalf("%q was rung on Plain Bob Minor", called)
		} else if !strings.Contains(err.Error(), "the calls it carries are b, s") {
			t.Fatalf("%q gave %v", called, err)
		}
	}
	// And the letters it does carry ring, under either case.
	for _, called := range []string{"bbb", "BBB", "sss", "pbps"} {
		if _, err := Build(minor, called); err != nil {
			t.Fatalf("%q was refused: %v", called, err)
		}
	}
}
