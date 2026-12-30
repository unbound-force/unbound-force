// Package runtimeversion is the single opencode version decision point
// (SC-FR-025, design D1 of scaffold-v2-dual-emission): it parses strict
// three-component versions and probes the opencode runtime's major
// version line through a bounded `opencode --version` execution. The
// scaffold gate, doctor, and installer all delegate to this leaf
// package and MUST NOT grow a second version detector. The package
// imports neither internal/scaffold nor internal/setup, so the
// delegating packages cannot form an import cycle (a setup-resident
// wrapper would force setup -> scaffold -> setup).
package runtimeversion

import (
	"fmt"
	"strings"
)

// Version is a strictly parsed three-component version
// (major.minor.patch) with uint32 components, as reported by version
// commands such as `opencode --version` and `node --version`.
type Version struct {
	// Major is the first version component.
	Major uint32
	// Minor is the second version component.
	Minor uint32
	// Patch is the third version component.
	Patch uint32
}

// String returns the version formatted as major.minor.patch.
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// Parse parses a version command's output into a Version. The value
// must be exactly three ASCII decimal components separated by periods.
// A single trailing newline (LF or CRLF) and surrounding ASCII spaces
// and tabs are trimmed, and when allowVPrefix is true a single leading
// "v" (as `node --version` prints) is accepted. Empty components,
// leading zeroes, non-digit characters, and components that overflow
// uint32 are rejected. Parse is a pure parser: it does not decide
// which majors are supported. Probe owns that classification.
func Parse(output []byte, allowVPrefix bool) (Version, error) {
	value := string(output)
	if strings.HasSuffix(value, "\r\n") {
		value = strings.TrimSuffix(value, "\r\n")
	} else if strings.HasSuffix(value, "\n") {
		value = strings.TrimSuffix(value, "\n")
	}
	value = trimASCIISpaceAndTab(value)
	if allowVPrefix && strings.HasPrefix(value, "v") {
		value = value[1:]
	}
	parts := strings.Split(value, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("version must contain exactly three ASCII decimal components")
	}

	components := [3]uint32{}
	for index, part := range parts {
		component, err := parseUint32VersionComponent(part)
		if err != nil {
			return Version{}, fmt.Errorf("version component %d: %w", index+1, err)
		}
		components[index] = component
	}
	return Version{Major: components[0], Minor: components[1], Patch: components[2]}, nil
}

// trimASCIISpaceAndTab trims ASCII spaces and tabs from both ends of a
// version component string, leaving other whitespace (which Parse
// rejects) intact.
func trimASCIISpaceAndTab(value string) string {
	return strings.Trim(value, " \t")
}

// parseUint32VersionComponent parses one strictly ASCII decimal version
// component. Empty values, leading zeroes, non-digit characters, and
// values exceeding uint32 are rejected with a naming error.
func parseUint32VersionComponent(value string) (uint32, error) {
	if value == "" {
		return 0, fmt.Errorf("component is empty")
	}
	if len(value) > 1 && value[0] == '0' {
		return 0, fmt.Errorf("leading zeroes are not allowed")
	}
	if len(value) > 10 {
		return 0, fmt.Errorf("component exceeds uint32")
	}

	var parsed uint32
	for _, character := range []byte(value) {
		if character < '0' || character > '9' {
			return 0, fmt.Errorf("component must contain ASCII digits only")
		}
		digit := uint32(character - '0')
		if parsed > (^uint32(0)-digit)/10 {
			return 0, fmt.Errorf("component exceeds uint32")
		}
		parsed = parsed*10 + digit
	}
	return parsed, nil
}
