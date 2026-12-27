package version

import "testing"

func TestParseSemantic(t *testing.T) {
	tests := []struct {
		input string
		want  Semantic
		ok    bool
	}{
		{"v1.2.3", Semantic{Major: 1, Minor: 2, Patch: 3}, true},
		{"v10.20.30", Semantic{Major: 10, Minor: 20, Patch: 30}, true},
		{"v1.0.0-beta", Semantic{Major: 1, PreRelease: "beta"}, true},
		{"v1.0.0-rc.1", Semantic{Major: 1, PreRelease: "rc.1"}, true},
		{"1.2.3", Semantic{}, false},
		{"v1.2", Semantic{}, false},
		{"v1.2.3.4", Semantic{}, false},
		{"", Semantic{}, false},
	}

	for _, tt := range tests {
		got, ok := ParseSemantic(tt.input)
		if got != tt.want || ok != tt.ok {
			t.Errorf("ParseSemantic(%q) = %+v, %v; want %+v, %v", tt.input, got, ok, tt.want, tt.ok)
		}
	}
}

// Parsing a version and printing it again should not change it
func TestParseStaysSame(t *testing.T) {
	for _, input := range []string{"v1.0.0", "v1.0.0-beta", "0.116.19+1.21.1", "mc1.21.1"} {
		if got := Parse(input).String(); got != input {
			t.Errorf("Parse(%q).String() = %q", input, got)
		}
	}
}

func TestIsNewerThan(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		// basic versions
		{"v2.0.0", "v1.9.9", true},
		{"v1.10.0", "v1.9.0", true},
		{"v1.0.2", "v1.0.1", true},
		{"v1.0.0", "v1.0.0", false},
		{"v1.0.0", "v2.0.0", false},

		// full version is newer than prerelease
		{"v1.0.0", "v1.0.0-beta", true},
		{"v1.0.0-beta", "v1.0.0", false},

		// prereleases are crazy
		{"v1.0.0-foo", "v1.0.0-bar", false},
		{"v1.0.1-foo", "v1.0.0-bar", true},
	}

	for _, tt := range tests {
		if got := Parse(tt.a).IsNewerThan(Parse(tt.b)); got != tt.want {
			t.Errorf("%s newer than %s = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}
