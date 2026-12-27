package cmd

import "testing"

func Test_newMatcher(t *testing.T) {
	tests := []struct {
		name       string
		term       string
		isRegex    bool
		ignoreCase bool
		line       string
		want       bool
	}{
		{"substring", "git", false, false, "sudo git pull", true},
		{"substring respects case", "GIT", false, false, "git pull", false},
		{"substring ignoring case", "GIT", false, true, "git pull", true},
		{"substring treats regex characters literally", "g.t", false, false, "git pull", false},
		{"regex", "^git (pull|push)$", true, false, "git push", true},
		{"regex anchor does not match", "^git", true, false, "sudo git pull", false},
		{"regex respects case", "^GIT", true, false, "git pull", false},
		{"regex ignoring case", "^nope|PULL$", true, true, "git pull", true},
		{"regex ignoring case keeps character classes", `git\Spull`, true, true, "git pull", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches, err := newMatcher(tt.term, tt.isRegex, tt.ignoreCase)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := matches(tt.line); got != tt.want {
				t.Errorf("matching %q against %q: expected %t and got %t", tt.term, tt.line, tt.want, got)
			}
		})
	}
}

func Test_newMatcherInvalidRegex(t *testing.T) {
	if _, err := newMatcher("git (", true, false); err == nil {
		t.Error("expected an error for an invalid regular expression")
	}

	if _, err := newMatcher("git (", false, false); err != nil {
		t.Errorf("a plain search term should not be parsed as a regular expression: %v", err)
	}
}
