package scaffold

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/unbound-force/unbound-force/internal/schemas"
)

// reviewMatrixSchemaAsset is the embedded path of the canonical review
// matrix v3 JSON Schema the merge validates against (AP-004: embedded
// assets, never the runtime filesystem).
const reviewMatrixSchemaAsset = "uf/schemas/review-matrix/v3.schema.json"

// reviewerCapabilitiesAsset is the embedded path of the canonical
// reviewer-capabilities manifest the merge enrolls its candidates
// against (specs/038 FR-010, AP-004).
const reviewerCapabilitiesAsset = "uf/reviewer-capabilities.yaml"

// reviewMatrixAsset is the embedded path of the canonical review
// matrix template. Its deployed copy (.uf/review-matrix.yaml via
// mapAssetPath) is the file scaffold.Run's user-owned branch merges
// into (specs/038 FR-005, task T011): the file stays user-owned —
// isToolOwned keeps returning false for it — so a plain init merges
// missing shipped reviewers into the user's bytes instead of
// replacing them, while --force keeps the explicit-replace path and
// a fresh deploy keeps creating the template outright.
const reviewMatrixAsset = "uf/review-matrix.yaml"

// ReviewMatrixSchema returns the raw content of the embedded canonical
// review matrix v3 JSON Schema (reviewMatrixSchemaAsset) — the same
// bytes the uf init merge validates against (AP-004: embedded assets,
// never the runtime filesystem). internal/doctor's review matrix check
// (specs/038 FR-011) consumes it through this narrow accessor, following
// the DevcontainerContent precedent: one asset, one exported reader, no
// general embedded-asset API, so doctor and init can never disagree
// about which schema is canonical.
func ReviewMatrixSchema() ([]byte, error) {
	return assetContent(reviewMatrixSchemaAsset)
}

// ReviewerCapabilities returns the raw content of the embedded canonical
// reviewer-capabilities manifest (reviewerCapabilitiesAsset) — the same
// bytes the merge enrolls its candidates against (specs/038 FR-010).
// internal/doctor derives both the shipped review-capable enrollment and
// the security class (FR-017) from these bytes, so the doctor advisory
// and the uf init merge can never disagree about who is shipped.
func ReviewerCapabilities() ([]byte, error) {
	return assetContent(reviewerCapabilitiesAsset)
}

// ReviewMatrixMergeResult reports the outcome of one review matrix
// merge pass (specs/038 FR-005/FR-006/FR-016/FR-020). The three
// reporting maps are never nil; each maps a merge-candidate agent name
// to the dispatch modes where that candidate's outcome applied, with
// every mode list ordered as ReviewModes returns them (code, spec,
// triage, feedback). A mode appears in exactly one outcome per
// candidate: a candidate already listed in a mode's advisor list is
// not reported at all, while a candidate both disabled and
// superseder-suppressed in one mode appears in both skip maps for that
// mode — the two suppression conditions are independent (specs/038
// FR-005 edge case) and neither may be silent.
type ReviewMatrixMergeResult struct {
	// Merged holds the merged matrix bytes. When Changed is false it is
	// exactly the bytes passed to MergeReviewMatrix (the same slice,
	// never re-encoded), so a no-op merge leaves every file — canonical
	// or hand-edited — byte-identical. When Changed is true it holds the
	// re-encoded document, which for canonical-style (template-derived,
	// 2-space) files differs from the input only by the appended advisor
	// lines and the materialized advisor blocks those appends demanded.
	Merged []byte
	// Changed reports whether at least one advisor entry was appended.
	// Skip reports do not set it: a merge that only suppressed
	// candidates changes nothing on disk.
	Changed bool
	// Added maps each appended candidate to the modes where it was
	// appended, in ReviewModes order.
	Added map[string][]string
	// SkippedDisabled maps each candidate suppressed by the disabled key
	// to the modes where it was suppressed, in ReviewModes order.
	SkippedDisabled map[string][]string
	// SkippedSuperseded maps each candidate suppressed by a listed
	// superseding reviewer to the modes where it was suppressed, in
	// ReviewModes order.
	SkippedSuperseded map[string][]string
}

// MergeReviewMatrix computes the uf init reviewer merge (specs/038
// FR-005, FR-006, FR-010, FR-020; task T010) over existing review
// matrix bytes and returns the merged bytes plus the reporting maps.
// It is pure: no filesystem reads or writes, no globals — the embedded
// schema and capabilities assets are the only inputs beyond existing.
// The Run-path wiring (task T011) calls it and owns the atomic write
// via writeReviewMatrixAtomically.
//
// Validation first, fail-closed (FR-002): existing is validated against
// the embedded v3 schema plus the shipped-enrollment pass
// (schemas.ValidateReviewMatrix) before any merge work; on failure the
// wrapped error is returned and no merged bytes are produced. A
// malformed disabled entry therefore never reaches the merge.
//
// Candidates are the currently shipped review-capable personas
// (schemas.ShippedReviewers over the embedded manifest — FR-010);
// custom and retired agents are never candidates. For each candidate ×
// dispatch mode (ReviewModes), the FR-005 conditions decide the
// outcome: a candidate already listed in advisor[mode] is left alone
// and unreported; a candidate disabled for that mode (flat or per-mode
// shape, via DisabledSet) is reported under SkippedDisabled; a
// candidate whose superseder (SupersedersOf) is listed in that mode is
// reported under SkippedSuperseded; otherwise the candidate is appended
// to the END of that mode's advisor sequence — materializing the
// sequence when it does not exist yet (see below) — and reported under
// Added. Candidates are evaluated in sorted name order and modes in
// ReviewModes order, so appends and reports are deterministic.
//
// Comment-aware editing (FR-006): existing is parsed with
// gopkg.in/yaml.v3 into a Node tree, appends are scalar nodes added to
// each mode sequence's Content, and the tree is re-encoded with
// SetIndent(2). Chosen over a full remarshal (drops comments and
// reorders keys) and over goccy/go-yaml's comment-aware path because
// the yaml.v3 Node round-trip is a verified byte fixed-point on the
// canonical fixtures — TestMergeReviewMatrix_AdoptsMissingReviewerInEveryMode
// and TestMergeReviewMatrix_CompleteMatricesRoundTripUnchanged pin it —
// and yaml.v3 is the parser the schema validation pass already uses.
// Every other node — profiles, defaults, always, runs,
// risk_augmentation, limits, custom agents, and inline comments
// (HeadComment/LineComment/FootComment ride on the nodes) — survives
// verbatim. When zero appends happen the input bytes are returned
// untouched (no re-encode), so the no-op contract holds for files of
// any indentation style; when appends do happen, user files written
// with non-canonical indentation may re-indent on encode — semantic
// preservation is the contract there, while byte-stability beyond the
// appended advisor lines — and the materialized advisor blocks those
// appends demanded — is the contract for canonical-style files.
//
// The audited surface beyond the canonical block style (task T013)
// rides the same contract: quoted advisor entries keep their quoting
// style and count as present (the membership check reads node values,
// not source bytes), flow-style advisor lists stay flow with appends
// landing inline, head and foot comments ride their nodes, and CRLF
// input is normalized to LF by the encoder when appends re-encode the
// file — the non-canonical semantic-preservation contract above.
// Alias-referenced mode lists (advisor.<mode>: *name) are the
// documented boundary: validation resolves aliases into plain values,
// this Node pass deliberately does not follow them, so an alias-valued
// list is preserved verbatim and its mode is skipped — the
// mode-sequence guard in the loop below documents the full contract
// and the FR-006-for-FR-005 trade it protects.
//
// Absent advisor structure is materialized, never silently skipped.
// The spec's state machine (data-model transition 2) appends a
// candidate whenever `advisor[mode] ∌ agent && disabled ∌
// (agent,mode) && no superseder ∈ advisor[mode]` — and for a mode
// with no advisor list the first condition is vacuously true, so the
// reviewer MUST be appended, which requires creating the list (FR-005;
// FR-008 counts a missing reviewer as a candidate to add). The v3
// schema makes `advisor` and every mode key optional, so an absent
// list is a schema-valid state a user may hold; leaving it untouched
// would strand that user in the loop uf doctor's FR-011 advisory
// prescribes — "re-run 'uf init' or add to disabled[mode]" — because
// the advised init could never fulfill its half. FR-006's
// "only append missing advisor entries" governs EXISTING fields;
// creating the containing list when a mode key (or the whole advisor
// block) is absent is the infrastructure that append requires. The
// user's escape hatch for keeping a reviewer out of a mode stays
// `disabled`. Materialization happens only when at least one candidate
// qualifies for that mode: a mode whose every candidate is suppressed
// stays absent, and a merge with zero appends anywhere still returns
// the input bytes untouched. A materialized mode key goes at the END
// of the advisor mapping's keys, and a materialized advisor block at
// the END of the top-level mapping — the position where yaml.v3
// round-trips stably, because appending to mapping Content is the
// same in-place operation the sequence appends perform (no existing
// node moves, is restyled, or loses comments) and the emitted block
// re-parses identically on the next merge, keeping
// merge(merge(x)) == merge(x).
func MergeReviewMatrix(existing []byte) (*ReviewMatrixMergeResult, error) {
	schemaData, err := assetContent(reviewMatrixSchemaAsset)
	if err != nil {
		return nil, fmt.Errorf("read embedded review matrix schema: %w", err)
	}
	capabilitiesData, err := assetContent(reviewerCapabilitiesAsset)
	if err != nil {
		return nil, fmt.Errorf("read embedded reviewer capabilities: %w", err)
	}
	if err := schemas.ValidateReviewMatrix(schemaData, existing, capabilitiesData); err != nil {
		return nil, fmt.Errorf("validate review matrix: %w", err)
	}

	candidates, err := schemas.ShippedReviewers(capabilitiesData)
	if err != nil {
		return nil, fmt.Errorf("derive shipped reviewers: %w", err)
	}
	// ShippedReviewers returns a map; sorting its keys makes the
	// candidate order — and therefore the append order within a mode —
	// deterministic regardless of Go map iteration order.
	candidateNames := make([]string, 0, len(candidates))
	for name := range candidates {
		candidateNames = append(candidateNames, name)
	}
	slices.Sort(candidateNames)

	var doc yaml.Node
	if err := yaml.Unmarshal(existing, &doc); err != nil {
		return nil, fmt.Errorf("parse review matrix YAML: %w", err)
	}

	result := &ReviewMatrixMergeResult{
		Merged:            existing,
		Added:             map[string][]string{},
		SkippedDisabled:   map[string][]string{},
		SkippedSuperseded: map[string][]string{},
	}

	// The document content is the root mapping; validation guarantees
	// an object document, so a contentless or non-mapping root degrades
	// to a no-op result rather than a panic — materialization only
	// ever writes into a real mapping.
	var root *yaml.Node
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		root = doc.Content[0]
	}
	if root == nil || root.Kind != yaml.MappingNode {
		return result, nil
	}

	var disabledSpec any
	if disabledNode := mappingValueForKey(root, "disabled"); disabledNode != nil {
		if err := disabledNode.Decode(&disabledSpec); err != nil {
			return nil, fmt.Errorf("decode review matrix disabled entries: %w", err)
		}
	}
	// NewDisabledSet normalizes both schema-validated shapes (flat list
	// and per-mode map); validation has already rejected malformed
	// values, so this only needs the not-disabled lookup (FR-005
	// condition 2).
	disabled := NewDisabledSet(disabledSpec)

	advisorNode := mappingValueForKey(root, "advisor")
	if advisorNode != nil && advisorNode.Kind != yaml.MappingNode {
		// Post-validation the advisor block is a plain mapping or an
		// alias that resolves to one. The alias form is reachable:
		// `disabled: &d {...}; advisor: *d` validates — both shapes
		// are mode-to-agentArray mappings — while this Node pass sees
		// an AliasNode. Either way there is nothing to merge into:
		// degrade to a no-op rather than inventing structure around a
		// shape the merge does not understand; an alias-valued advisor
		// block is preserved verbatim, like the alias-valued mode
		// lists the loop guard below documents.
		return result, nil
	}

	appends := 0
	for _, mode := range ReviewModes() {
		modeSeq := mappingValueForKey(advisorNode, mode)
		if modeSeq != nil && modeSeq.Kind != yaml.SequenceNode {
			// Present but not a plain sequence: REACHABLE
			// post-validation when a mode list is an alias
			// (advisor.<mode>: *name). Validation decodes into plain
			// values — aliases resolved — so such a matrix is
			// schema-valid, but this Node pass sees an AliasNode. The
			// supported merge surface is real sequence nodes, block
			// style (canonical) or flow style, which appends edit in
			// place and the encoder preserves verbatim otherwise. An
			// alias-valued list is preserved verbatim too, but
			// skipped: no append, no report, no rewrite, no
			// corruption. Following the alias would append into the
			// shared target — silently mutating every field anchored
			// to it (for example risk_augmentation.agents) — trading
			// FR-006 preservation for FR-005 adoption on a shape the
			// spec does not settle, so the merge stays
			// preservation-first. A list anchored INSIDE advisor
			// still adopts missing reviewers through its anchored
			// mode (every alias mode resolves to the appended
			// target); a mode aliased to another field never gains
			// the reviewer — the escape hatches are unsharing the
			// alias or listing the reviewer under disabled.
			continue
		}
		members := sequenceMemberSet(modeSeq)
		// qualifying collects the candidates an ABSENT mode list must
		// gain; existing sequences are appended in place below.
		var qualifying []string
		for _, candidate := range candidateNames {
			// Present → not reported at all (FR-005 condition 1). For
			// an absent list the member set is empty, so every
			// candidate is absent — the data model's vacuous case.
			if members[candidate] {
				continue
			}
			suppressed := false
			// Disabled → observable skip (FR-005 condition 2, FR-016).
			if disabled.IsDisabled(candidate, mode) {
				result.SkippedDisabled[candidate] = append(result.SkippedDisabled[candidate], mode)
				suppressed = true
			}
			// Superseder listed → observable skip (FR-005 condition 3,
			// FR-020). Independent of disabled: both may hold for one
			// (candidate, mode) and both are reported. An absent list
			// cannot carry listings, so this never fires there — the
			// evaluation stays uniform across existing and absent
			// modes.
			if supersederListed(members, SupersedersOf(candidate)) {
				result.SkippedSuperseded[candidate] = append(result.SkippedSuperseded[candidate], mode)
				suppressed = true
			}
			if suppressed {
				continue
			}
			if modeSeq != nil {
				// Append at the END of the mode's existing advisor
				// sequence (FR-005) as a plain scalar; the encoder
				// places it at the sequence's indentation.
				modeSeq.Content = append(modeSeq.Content, &yaml.Node{
					Kind:  yaml.ScalarNode,
					Tag:   "!!str",
					Value: candidate,
				})
			} else {
				qualifying = append(qualifying, candidate)
			}
			result.Added[candidate] = append(result.Added[candidate], mode)
			appends++
		}
		// Materialize the absent mode list, but only when at least one
		// candidate qualified for it (FR-005's vacuous absent-list
		// condition, FR-008's missing ⇒ candidate posture, and the
		// doctor-advice loop it prevents — see the doc comment). A
		// mode whose every candidate was suppressed stays absent, so
		// the zero-append no-op contract below still holds.
		if modeSeq == nil && len(qualifying) > 0 {
			if advisorNode == nil {
				advisorNode = materializedAdvisorMapping(root)
			}
			appendMaterializedModeList(advisorNode, mode, qualifying)
		}
	}

	if appends == 0 {
		// Nothing appended: return the input bytes untouched — no
		// re-encode, so the no-op contract holds for any indentation
		// style, not just canonical files.
		return result, nil
	}

	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	// The canonical matrix style is 2-space indentation; the round-trip
	// is a byte fixed-point at this indent (pinned by the adoption
	// tests), so canonical files change only by the appended lines.
	encoder.SetIndent(2)
	if err := encoder.Encode(&doc); err != nil {
		return nil, fmt.Errorf("encode merged review matrix: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("finalize merged review matrix encoding: %w", err)
	}
	result.Merged = buf.Bytes()
	result.Changed = true
	return result, nil
}

// writeReviewMatrixAtomically writes data to path through a temp file
// plus rename (specs/038 FR-018; task T010): the temp file is created
// in the target's own directory — rename is only atomic within one
// filesystem — written, synced, set to 0o644 (SC-005; os.CreateTemp
// creates 0o600), and renamed over the target. On any failure the temp
// file is removed and the target keeps its prior bytes byte-identical;
// the returned error names the target path. The sync before the rename
// keeps a post-rename process death from surfacing partially written
// content.
func writeReviewMatrixAtomically(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".*.review-matrix.tmp")
	if err != nil {
		return fmt.Errorf("write review matrix %s: create temp file: %w", path, err)
	}
	tmpPath := tmp.Name()

	// fail discards the temp file and wraps err with the failing step
	// and the target path. It is never invoked after a successful
	// rename — the temp file has become the target.
	fail := func(step string, err error) error {
		_ = tmp.Close() // best-effort; the primary error is what matters
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write review matrix %s: %s: %w", path, step, err)
	}

	if _, err := tmp.Write(data); err != nil {
		return fail("write temp file", err)
	}
	if err := tmp.Sync(); err != nil {
		return fail("sync temp file", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		return fail("set temp file permissions", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write review matrix %s: close temp file: %w", path, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write review matrix %s: replace existing file: %w", path, err)
	}
	return nil
}

// applyReviewMatrixMerge wires the pure merge engine into
// scaffold.Run's per-asset walk (specs/038 FR-005/FR-007/FR-018, task
// T011): it merges existing — the user's on-disk .uf/review-matrix.yaml
// bytes, read by the loop before the ownership branches — against the
// shipped reviewer set and records the disposition on result. It lives
// here, beside the engine and the atomic writer it composes, so the
// loop keeps a single call site; the plugin-manifest merge in the same
// loop is the structural precedent, and the matrix is its user-owned
// analog — the user's bytes stay authoritative and the shipped template
// only contributes missing advisor entries, where the plugin manifest
// keeps shipped pins authoritative and preserves only user-added
// packages.
//
// Fail-closed per FR-002 ("before any merge proceeds"): MergeReviewMatrix
// validates existing against the embedded v3 schema plus the
// shipped-enrollment pass before any merge work, so a schema- or
// enrollment-invalid matrix fails the whole init run — the error is
// wrapped with the deployed path — rather than proceeding with a
// half-understood policy. Init therefore fails on any invalid matrix
// instead of silently skipping it; the uf doctor diagnostic advisory
// that names the offending entry (FR-011) lands in a later phase, and
// until then this error is the only signal.
//
// The force/no-force split is the loop's, not this function's: the
// caller reaches here only after the --force branch (explicit
// canonical-template replace, Overwritten group — never a merge) and
// the fresh-init branch (template creation, Created group — nothing to
// merge into) have both returned, and only for the user-owned matrix.
//
// The disposition splits three ways. A no-op merge with no skip
// reports (Changed false, both skip maps empty — every shipped
// reviewer already listed in every mode) keeps today's user-owned
// behavior: the matrix is recorded under Skipped, its bytes stay
// untouched, and the entry formatter below is never reached, so an
// unchanged matrix never contributes a Result.Updated entry. A
// PURE-SKIP no-op (Changed false, but at least one candidate was
// suppressed — by disabled, SkippedDisabled, or by a listed
// superseder, SkippedSuperseded) still reports the matrix under
// Updated with only the skip clauses and writes nothing: res.Merged
// is the input slice, so the on-disk bytes were already correct and
// the entry is the suppression's audit trail, not a file-change
// claim. FR-016 ("the 'updated' report for the matrix file MUST name
// that reviewer and the suppressed modes ... so suppression by
// configuration is visible at the point of merge") and FR-020's
// mirror for superseding skips leave no room for a silent
// suppression, and the spec's edge case is blunt — "No suppression
// is silent (FR-015..FR-017)" — while US1's dispatch surfaces never
// see a reviewer the matrix does not list, so this report is the only
// init-time observation point. That reconciles both skip classes with
// the T050-pinned convention (task T022's ensure work): skip
// suppression is a reported observation, a no-op with no skips is
// not. A merge that appended advisor
// entries writes atomically through writeReviewMatrixAtomically —
// FR-018: the on-disk file is either fully merged or byte-identical to
// its prior state — and reports the matrix under Updated with the entry
// formatReviewMatrixMergeEntry renders (FR-007/FR-016/FR-020; task
// T012): the merge detail in parentheses after the deployed path, the
// reporting style the plugin-manifest merger established
// (internal/scaffold/plugin_activation.go, mergePluginManifest).
func applyReviewMatrixMerge(outPath, outRel string, existing []byte, result *Result) error {
	res, err := MergeReviewMatrix(existing)
	if err != nil {
		return fmt.Errorf("merge %s: %w", outRel, err)
	}
	if !res.Changed {
		if len(res.SkippedDisabled) == 0 && len(res.SkippedSuperseded) == 0 {
			// Nothing to adopt, nothing suppressed: every shipped
			// reviewer is already listed in every mode, so the user's
			// matrix keeps both its bytes and the skip disposition a
			// user-owned file gets today.
			result.Skipped = append(result.Skipped, outRel)
			return nil
		}
		// Pure-skip no-op (FR-016/FR-020 reconciliation, task T022):
		// no advisor entry was appended — res.Merged is the input
		// slice, so there is nothing to write — but the merge
		// suppressed at least one candidate, and every suppression is
		// an observable: the formatter renders only the skip clauses
		// for the updated report. See the doc comment above for the
		// spec citations and the T050 convention this aligns with.
		result.Updated = append(result.Updated, formatReviewMatrixMergeEntry(outRel, res))
		return nil
	}
	if err := writeReviewMatrixAtomically(outPath, res.Merged); err != nil {
		// Propagated unwrapped: every failure branch of the atomic
		// writer already names the target path — which contains the
		// deployed .uf/review-matrix.yaml relative path — so an extra
		// wrap here would name the file twice (FR-018).
		return err
	}
	result.Updated = append(result.Updated, formatReviewMatrixMergeEntry(outRel, res))
	return nil
}

// mergeReportAddedArrow joins an added clause's agent to its mode
// bracket: the Unicode → of the specs/038 data-model
// state-transition contract ("added divisor-X → [modes]"). The skip
// clauses deliberately carry a different glyph —
// mergeReportSkippedArrow — mirroring FR-016's example form
// ("skipped disabled: divisor-x -> [code]"). The integration tests
// pin both glyphs exactly, so neither constant may drift.
const (
	mergeReportAddedArrow   = " → "
	mergeReportSkippedArrow = " -> "
)

// formatReviewMatrixMergeEntry renders the Result.Updated entry for a
// changed review matrix merge (specs/038 FR-007/FR-016/FR-020; task
// T012): the deployed relative path followed by ONE parenthesized
// clause group carrying the merge detail after the path — the
// reporting style the plugin-manifest merger established
// (internal/scaffold/plugin_activation.go, mergePluginManifest).
//
// The clause order is deterministic and is the contract: every added
// clause first — "added <agent> → [<modes>]" with
// mergeReportAddedArrow — then every superseding skip — "skipped
// superseded: <agent> -> [<modes>]" — then every disabled skip —
// "skipped disabled: <agent> -> [<modes>]" — both skip forms carrying
// mergeReportSkippedArrow. Within a group the agents are sorted
// alphabetically, a group with no entries is omitted entirely, and
// the surviving clauses join with "; " inside the single
// parenthesized block. Mode lists render in the order the engine's
// reporting maps carry them — ReviewModes order, per
// ReviewMatrixMergeResult — not re-sorted here. A result carrying no
// clause at all renders as the empty string: applyReviewMatrixMerge
// reaches the formatter only on a changed merge or a pure-skip merge,
// and both always carry at least one clause — a changed merge an
// Added entry, a pure-skip merge a skip entry — so the empty return
// is a totality guard, never a report a caller could append.
func formatReviewMatrixMergeEntry(outRel string, res *ReviewMatrixMergeResult) string {
	clauses := slices.Concat(
		mergeReportClauses("added ", mergeReportAddedArrow, res.Added),
		mergeReportClauses("skipped superseded: ", mergeReportSkippedArrow, res.SkippedSuperseded),
		mergeReportClauses("skipped disabled: ", mergeReportSkippedArrow, res.SkippedDisabled),
	)
	if len(clauses) == 0 {
		return ""
	}
	return fmt.Sprintf("%s (%s)", outRel, strings.Join(clauses, "; "))
}

// mergeReportClauses renders one reporting map's clauses in the
// entry's deterministic order: agents sorted alphabetically, each
// clause carrying the group's prefix and arrow and the agent's modes
// space-joined inside square brackets. An empty group renders no
// clauses at all.
func mergeReportClauses(prefix, arrow string, group map[string][]string) []string {
	if len(group) == 0 {
		return nil
	}
	agents := make([]string, 0, len(group))
	for agent := range group {
		agents = append(agents, agent)
	}
	slices.Sort(agents)
	clauses := make([]string, 0, len(agents))
	for _, agent := range agents {
		clauses = append(clauses,
			fmt.Sprintf("%s%s%s[%s]", prefix, agent, arrow, strings.Join(group[agent], " ")))
	}
	return clauses
}

// mappingValueForKey returns the value node paired with key in a
// mapping node, or nil when node is nil, is not a mapping, or lacks
// the key. Post-validation the review matrix's relevant values are
// mappings and sequences; the nil returns signal absent structure,
// which the merge materializes only when a qualifying append demands
// it (see MergeReviewMatrix).
func mappingValueForKey(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

// materializedAdvisorMapping appends a fresh advisor mapping block to
// the END of the top-level root mapping and returns the new mapping
// node. End-of-mapping is the placement that round-trips stably:
// appending key/value nodes to existing Content is the same in-place
// operation the sequence appends perform — no existing node moves, is
// restyled, or loses its comments — and the SetIndent(2) encoder emits
// keys in Content order, so the block lands after the last top-level
// key and re-parses identically on the next merge (idempotence).
// Splicing the block in anywhere earlier would relocate existing
// content for no benefit.
func materializedAdvisorMapping(root *yaml.Node) *yaml.Node {
	advisorNode := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	root.Content = append(root.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "advisor"},
		advisorNode)
	return advisorNode
}

// appendMaterializedModeList appends a mode key and a fresh sequence
// carrying qualifying — the candidates that must be added to a mode
// whose advisor list was absent, in the engine's sorted candidate
// order — to the END of the advisor mapping's keys. The new nodes
// carry no style overrides and no comments, so the SetIndent(2)
// encoder renders them in the canonical block style: mode key at the
// mapping's indent, items two spaces deeper, matching the surrounding
// entries of a canonical-style file.
func appendMaterializedModeList(advisorNode *yaml.Node, mode string, qualifying []string) {
	modeSeq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, candidate := range qualifying {
		modeSeq.Content = append(modeSeq.Content, &yaml.Node{
			Kind:  yaml.ScalarNode,
			Tag:   "!!str",
			Value: candidate,
		})
	}
	advisorNode.Content = append(advisorNode.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: mode},
		modeSeq)
}

// sequenceMemberSet returns the scalar values of a sequence node as a
// membership set. Non-scalar entries — impossible in a validated
// advisor list — are skipped, so they can never look like a listed
// reviewer.
func sequenceMemberSet(node *yaml.Node) map[string]bool {
	members := make(map[string]bool)
	if node == nil || node.Kind != yaml.SequenceNode {
		return members
	}
	for _, item := range node.Content {
		if item.Kind == yaml.ScalarNode {
			members[item.Value] = true
		}
	}
	return members
}

// supersederListed reports whether any of the superseding reviewers is
// present in members, the FR-020 suppression lookup: a candidate is
// not added to a mode whose advisor list already covers its ground via
// a superseder.
func supersederListed(members map[string]bool, superseding []string) bool {
	for _, superseder := range superseding {
		if members[superseder] {
			return true
		}
	}
	return false
}
