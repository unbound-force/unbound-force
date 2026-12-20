package scaffold

// ReviewModes returns the review dispatch mode names the review
// matrix addresses, in schema order: code, spec, triage, feedback
// (specs/038 data-model: the four keys of the v3 schema's
// advisorModes and disabledSpec per-mode form). The init merge
// (FR-005) and the doctor advisory (FR-011) both iterate exactly
// this set, so the mode list is single-sourced here rather than
// copied per consumer. The returned slice is freshly allocated:
// callers may mutate or retain it without affecting later calls
// (CS-007, no shared mutable state).
func ReviewModes() []string {
	return []string{"code", "spec", "triage", "feedback"}
}

// isReviewMode reports whether mode is one of the four dispatch
// modes returned by ReviewModes. It is the single gate that keeps
// unknown modes out of the normalized pair set: pairs are stored
// only for these modes, so a lookup with any other mode misses and
// the caller observes the documented assumption that unknown modes
// are never suppressed.
func isReviewMode(mode string) bool {
	for _, m := range ReviewModes() {
		if mode == m {
			return true
		}
	}
	return false
}

// disabledPair is one normalized suppression pair: a reviewer agent
// name and the dispatch mode it is suppressed in.
type disabledPair struct {
	agent string
	mode  string
}

// DisabledSet is the normalized set of (agent, mode) suppression
// pairs derived from the review matrix disabled key (specs/038
// FR-001, data-model "Disabled Entry"). A flat disabled list
// suppresses each listed agent in all four dispatch modes; a
// per-mode map suppresses each listed agent only in the modes that
// list it.
//
// The zero value is an empty set: IsDisabled reports false for
// every (agent, mode) pair. A constructed set is never mutated
// after NewDisabledSet returns, so it is safe for concurrent reads.
type DisabledSet struct {
	// pairs holds one entry per normalized suppression pair. Only
	// pairs whose mode is one of the four dispatch modes
	// (ReviewModes) are stored, so a lookup for any other mode can
	// never match.
	pairs map[disabledPair]bool
}

// NewDisabledSet normalizes the schema-validated value of the
// review matrix disabled key into a DisabledSet. It accepts the two
// shapes the v3 schema's disabledSpec oneOf permits (specs/038
// FR-001), in the forms Go decoders produce for them:
//
//   - Flat form, a list of agent names applying to all four
//     dispatch modes, as []any (the shape gopkg.in/yaml.v3,
//     goccy/go-yaml, and encoding/json decode into) or []string.
//   - Per-mode form, a map of mode name to agent list, as
//     map[string]any (with []any or []string values) or
//     map[string][]string.
//
// A nil spec (absent key), an empty list, or an empty per-mode map
// yields an empty set: empty forms suppress nothing.
//
// NewDisabledSet does not re-validate its input. The v3 schema and
// the internal/schemas validator reject malformed values — unknown
// agents, non-list types, mixed shapes, duplicate entries, empty or
// null entries, wrong-case names — before this helper runs
// (FR-002), and callers must route validation first. Values that
// reach the helper despite that are skipped, never suppressive:
// unrecognized shapes, per-mode values that are not lists,
// non-string list entries, and per-mode keys outside the four
// dispatch modes contribute no pairs, so garbage input and unknown
// modes are never suppressed. The helper performs no I/O, keeps no
// global state, and returns no error; normalization has no failure
// mode to report.
func NewDisabledSet(spec any) DisabledSet {
	set := DisabledSet{pairs: make(map[disabledPair]bool)}
	switch shapes := spec.(type) {
	case []string: // Flat form, typed.
		for _, agent := range shapes {
			set.addFlat(agent)
		}
	case []any: // Flat form, as decoded into any.
		for _, entry := range shapes {
			if agent, ok := entry.(string); ok {
				set.addFlat(agent)
			}
		}
	case map[string][]string: // Per-mode form, typed.
		for mode, agents := range shapes {
			for _, agent := range agents {
				set.add(agent, mode)
			}
		}
	case map[string]any: // Per-mode form, as decoded into any.
		for mode, value := range shapes {
			switch agents := value.(type) {
			case []string:
				for _, agent := range agents {
					set.add(agent, mode)
				}
			case []any:
				for _, entry := range agents {
					if agent, ok := entry.(string); ok {
						set.add(agent, mode)
					}
				}
			}
		}
	}
	return set
}

// IsDisabled reports whether agent is suppressed from dispatch in
// mode by the normalized disabled pairs. Matching is exact and
// case-sensitive on both arguments: the schema and validator own
// name, pattern, and case enforcement (FR-002), so the helper
// compares strings without normalization. mode must be one of the
// four dispatch modes (ReviewModes); any other mode — unknown,
// empty, or wrongly cased — is never suppressed and returns false.
// The zero-value set suppresses nothing.
func (s DisabledSet) IsDisabled(agent, mode string) bool {
	return s.pairs[disabledPair{agent: agent, mode: mode}]
}

// addFlat records one flat-form agent as suppressed in every
// dispatch mode: the flat form applies to all modes (data-model
// "Disabled Entry").
func (s *DisabledSet) addFlat(agent string) {
	for _, mode := range ReviewModes() {
		s.add(agent, mode)
	}
}

// add records one (agent, mode) pair, dropping modes outside the
// four dispatch modes. Storing only canonical pairs is what makes
// IsDisabled report unknown modes as never suppressed.
func (s *DisabledSet) add(agent, mode string) {
	if !isReviewMode(mode) {
		return
	}
	s.pairs[disabledPair{agent: agent, mode: mode}] = true
}
