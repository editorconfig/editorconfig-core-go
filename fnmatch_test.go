package editorconfig //nolint:testpackage

import (
	"testing"
)

func TestTranslate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		pattern  string
		expected string
	}{
		{"a*e.c", `a[^/]*e\.c`},
		{"a**z.c", `a.*z\.c`},
		{"d/**/z.c", `d(?:/|/.*/)z\.c`},
		{"som?.c", `som[^/]\.c`},
		{"[\\]ab].g", `[\]ab]\.g`},
		{"[ab]].g", `[ab]]\.g`},
		{"ab[/c", `ab\[/c`},
		{"[", `\[`},
		{"foo[", `foo\[`},
		{"a[bc", `a\[bc`},
		{"*.{py,js,html}", `[^/]*\.(?:py|js|html)`},
		{"{single}.b", `\{single\}\.b`},
		{"{{,b,c{d}.i", `\{\{,b,c\{d\}\.i`},
		{"{a\\,b,cd}", `(?:a,b|cd)`},
		{"{e,\\},f}", `(?:e|\}|f)`},
		{"{a,{b,c}}", `(?:a|(?:b|c))`},
		{"{{a,b},c}", `(?:(?:a|b)|c)`},
		{"\\*.c", `\*\.c`},
		{"a\\?b", `a\?b`},
		{"\\{x,y}", `\{x,y\}`},
		{"c\\\\", `c\\`},
	}

	for _, test := range tests {
		t.Run(test.pattern, func(t *testing.T) {
			t.Parallel()

			result := translate(test.pattern)
			if result != test.expected {
				t.Errorf("%s != %s", test.expected, result)
			}
		})
	}
}

func TestFnmatchCaseEscapes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		pattern string
		match   string
		noMatch string
	}{
		{"a\\*", "a*", "abc"},
		{"a\\?", "a?", "ab"},
		{"\\{a", "{a", "a"},
		{"\\{a,b}", "{a,b}", "a"},
		{"a\\[b]", "a[b]", "ab"},
	}

	for _, test := range tests {
		t.Run(test.pattern, func(t *testing.T) {
			t.Parallel()

			for name, expected := range map[string]bool{test.match: true, test.noMatch: false} {
				result, err := FnmatchCase(test.pattern, name)
				if err != nil {
					t.Fatal(err)
				}

				if result != expected {
					t.Errorf("FnmatchCase(%q, %q) = %t, want %t", test.pattern, name, result, expected)
				}
			}
		})
	}
}

// TestFnmatchUnclosedBracket ensures an unclosed character class '[' in a
// pattern is treated as a literal '[' instead of panicking or returning an
// error. This matches the behaviour of the reference implementations.
func TestFnmatchUnclosedBracket(t *testing.T) {
	t.Parallel()

	tests := []struct {
		pattern string
		match   string
		noMatch string
	}{
		{"foo[", "foo[", "foo"},
		{"[", "[", "x"},
		{"a[bc", "a[bc", "abc"},
	}

	for _, test := range tests {
		t.Run(test.pattern, func(t *testing.T) {
			t.Parallel()

			for name, expected := range map[string]bool{test.match: true, test.noMatch: false} {
				result, err := FnmatchCase(test.pattern, name)
				if err != nil {
					t.Fatalf("FnmatchCase(%q, %q) returned error: %v", test.pattern, name, err)
				}

				if result != expected {
					t.Errorf("FnmatchCase(%q, %q) = %t, want %t", test.pattern, name, result, expected)
				}
			}
		})
	}
}
