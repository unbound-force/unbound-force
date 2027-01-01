package runtimeversion

import "testing"

// TestParse_AcceptsAnchoredASCIIVersions is the accept table relocated
// from internal/scaffold (design D1: same parsing, same table-driven
// tests). The cases pin the anchored ASCII grammar: one trailing
// newline, surrounding spaces and tabs, the optional v prefix, and the
// uint32 boundary.
func TestParse_AcceptsAnchoredASCIIVersions(t *testing.T) {
	tests := []struct {
		name         string
		output       string
		allowVPrefix bool
		want         Version
	}{
		{name: "node v prefix", output: "v20.0.0", allowVPrefix: true, want: Version{20, 0, 0}},
		{name: "node without v prefix", output: "24.1.2\n", allowVPrefix: true, want: Version{24, 1, 2}},
		{name: "npm CRLF and ASCII edge trim", output: "\t 11.6.2 \t\r\n", want: Version{11, 6, 2}},
		{name: "uint32 boundary", output: "24.4294967295.0", allowVPrefix: true, want: Version{24, 4294967295, 0}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Parse([]byte(test.output), test.allowVPrefix)
			if err != nil {
				t.Fatalf("Parse() error: %v", err)
			}
			if got != test.want {
				t.Errorf("Parse() = %+v, want %+v", got, test.want)
			}
		})
	}
}

// TestParse_RejectsMalformedAndOverflowValues is the reject table
// relocated from internal/scaffold (design D1: same parsing, same
// table-driven tests), extended with the grammar-edge cases doctor's
// deleted mirror pinned (Unicode digits, signs, prerelease and build
// metadata, extra terminal lines, uppercase V). The cases pin the
// strict rejections: npm's bare v prefix, leading zeroes, uint32
// overflow, non-digit characters, negative and float components.
func TestParse_RejectsMalformedAndOverflowValues(t *testing.T) {
	tests := []struct {
		name         string
		output       string
		allowVPrefix bool
	}{
		{name: "explicit npm v prefix", output: "v10.11.0"},
		{name: "major leading zero", output: "020.1.1", allowVPrefix: true},
		{name: "minor leading zero", output: "20.01.1", allowVPrefix: true},
		{name: "patch leading zero", output: "20.1.01", allowVPrefix: true},
		{name: "major overflow", output: "4294967296.1.1", allowVPrefix: true},
		{name: "minor overflow", output: "20.4294967296.1", allowVPrefix: true},
		{name: "patch overflow", output: "20.1.4294967296", allowVPrefix: true},
		{name: "malformed major", output: "x20.1.1", allowVPrefix: true},
		{name: "malformed minor", output: "20.x1.1", allowVPrefix: true},
		{name: "malformed patch", output: "20.1.x1", allowVPrefix: true},
		{name: "trailing garbage", output: "20.1.1garbage", allowVPrefix: true},
		{name: "negative component", output: "-20.1.1", allowVPrefix: true},
		{name: "positive sign", output: "+20.1.1", allowVPrefix: true},
		{name: "float component", output: "20.1.1.0", allowVPrefix: true},
		{name: "two components", output: "20.1", allowVPrefix: true},
		{name: "empty component", output: "20..1", allowVPrefix: true},
		{name: "whitespace component", output: "20. 1.1", allowVPrefix: true},
		{name: "embedded tab", output: "20.\t1.1", allowVPrefix: true},
		{name: "unicode digits", output: "２０.1.1", allowVPrefix: true},
		{name: "prerelease", output: "20.1.1-rc.1", allowVPrefix: true},
		{name: "build metadata", output: "20.1.1+build", allowVPrefix: true},
		{name: "bare carriage return", output: "20.1.1\r", allowVPrefix: true},
		{name: "two terminal line feeds", output: "20.1.1\n\n", allowVPrefix: true},
		{name: "extra line", output: "20.1.1\nextra", allowVPrefix: true},
		{name: "uppercase V prefix", output: "V20.1.1", allowVPrefix: true},
		{name: "empty", output: "", allowVPrefix: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse([]byte(test.output), test.allowVPrefix)
			if err == nil {
				t.Error("Parse() want error, got nil")
			}
		})
	}
}

// TestVersion_StringFormatsComponents pins the operator-facing
// rendering used in probe and doctor error and report text.
func TestVersion_StringFormatsComponents(t *testing.T) {
	got := Version{2, 6, 6}.String()
	if got != "2.6.6" {
		t.Errorf("Version.String() = %q, want %q", got, "2.6.6")
	}
}

// TestMajor_StringFormatsMajorLine pins the "v1"/"v2" rendering the
// doctor text output contract (SC-FR-030) consumes.
func TestMajor_StringFormatsMajorLine(t *testing.T) {
	if got := MajorV1.String(); got != "v1" {
		t.Errorf("MajorV1.String() = %q, want %q", got, "v1")
	}
	if got := MajorV2.String(); got != "v2" {
		t.Errorf("MajorV2.String() = %q, want %q", got, "v2")
	}
}
