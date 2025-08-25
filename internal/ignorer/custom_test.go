package ignorer

import (
	"testing"
)

func TestCustomIgnorer(t *testing.T) {
	patterns := []string{
		"*.log",
		"temp/**",
		"{*.tmp,*.bak}",
		"**/nested.log",
	}

	ignorer := NewCustomIgnorer(patterns)

	tests := []struct {
		path     string
		expected bool
	}{
		{"test.log", true},
		{"app.log", true},
		{"temp/file.txt", true},
		{"temp/deep/nested/file.txt", true},
		{"file.tmp", true},
		{"backup.bak", true},
		{"deep/nested/nested.log", true},
		{"normal.txt", false},
		{"src/main.go", false},
		{"project/debug.txt", false},
	}

	for _, test := range tests {
		result := ignorer.ShouldIgnore(test.path)
		if result != test.expected {
			t.Errorf("ShouldIgnore(%q) = %v, expected %v", test.path, result, test.expected)
		}
	}
}

func TestCustomIgnorerEmpty(t *testing.T) {
	ignorer := NewCustomIgnorer([]string{})

	if ignorer.ShouldIgnore("any/file.txt") {
		t.Error("Empty patterns should not ignore anything")
	}
}

func TestCustomIgnorerNil(t *testing.T) {
	var ignorer *CustomIgnorer

	if ignorer.ShouldIgnore("any/file.txt") {
		t.Error("Nil ignorer should not ignore anything")
	}
}
