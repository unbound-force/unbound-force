package fieldoutcomes

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	jschema "github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/unbound-force/unbound-force/internal/schemas"
)

// SkipModelDrift counts dispatch artifacts kept although their run
// model fields fail the schema (see modelDriftOnly).
const SkipModelDrift = "kept despite run model fields failing the schema"

// modelFields are the run and plan fields whose schema drift
// modelDriftOnly tolerates: they name models, which the tool reports
// but never joins on.
var modelFields = map[string]bool{
	"model_id": true, "requested_model": true, "provider": true,
	"resolved_parent_model": true, "resolved_parent_variant": true,
	"reported_model": true, "variant": true, "model": true,
}

// modelDriftOnly reports whether every leaf error of a validation
// failure sits on a model field of a run or plan entry.
func modelDriftOnly(err error) bool {
	var ve *jschema.ValidationError
	if !errors.As(err, &ve) {
		return false
	}
	var leaves []*jschema.ValidationError
	var walk func(e *jschema.ValidationError)
	walk = func(e *jschema.ValidationError) {
		if len(e.Causes) == 0 {
			leaves = append(leaves, e)
			return
		}
		for _, c := range e.Causes {
			walk(c)
		}
	}
	walk(ve)
	for _, l := range leaves {
		loc := l.InstanceLocation
		if len(loc) != 3 || (loc[0] != "runs" && loc[0] != "plan") || !modelFields[loc[2]] {
			return false
		}
	}
	return len(leaves) > 0
}

// Skip reasons, as counted in Skips.
const (
	SkipBadJSON       = "not JSON"
	SkipNotEnvelope   = "no artifact envelope"
	SkipSchema        = "fails its schema"
	SkipVersion       = "unknown schema version"
	SkipOwner         = "outside the owner filter"
	SkipNotPRCouncil  = "not a council review of a PR"
	SkipNoRepo        = "repo unknown"
	SkipUnknownRunIDs = "finding names an unknown run"
)

// Schemas holds the published schemas artifacts are validated
// against, keyed by schema version.
type Schemas struct {
	Dispatch map[string][]byte
	Triage   map[string][]byte
}

// LoadSchemas reads the review-dispatch and feedback-triage schemas
// from the repository's schemas directory.
func LoadSchemas(dir string) (*Schemas, error) {
	s := &Schemas{Dispatch: map[string][]byte{}, Triage: map[string][]byte{}}
	load := func(into map[string][]byte, sub string, versions ...string) error {
		for _, v := range versions {
			b, err := os.ReadFile(filepath.Join(dir, sub, "v"+v+".schema.json"))
			if err != nil {
				return fmt.Errorf("load %s schema %s: %w", sub, v, err)
			}
			into[v] = b
		}
		return nil
	}
	if err := load(s.Dispatch, "review-dispatch", "1.0.0", "1.1.0", "1.2.0"); err != nil {
		return nil, err
	}
	if err := load(s.Triage, "feedback-triage", "1.0.0", "1.1.0", "1.2.0"); err != nil {
		return nil, err
	}
	return s, nil
}

// envelope is the artifact envelope every hero artifact carries.
type envelope struct {
	Timestamp     time.Time       `json:"timestamp"`
	ArtifactType  string          `json:"artifact_type"`
	SchemaVersion json.RawMessage `json:"schema_version"`
	Payload       json.RawMessage `json:"payload"`
}

func (e envelope) version() string {
	var v string
	if json.Unmarshal(e.SchemaVersion, &v) != nil {
		return ""
	}
	return v
}

// readEnvelope parses an artifact envelope of the given type and
// validates its payload against the schema for its version.
func readEnvelope(data []byte, artifactType string, schemaFor map[string][]byte) (envelope, string) {
	var e envelope
	if json.Unmarshal(data, &e) != nil {
		return e, SkipBadJSON
	}
	if e.ArtifactType != artifactType || len(e.Payload) == 0 {
		return e, SkipNotEnvelope
	}
	schema, ok := schemaFor[e.version()]
	if !ok {
		return e, SkipVersion
	}
	if err := schemas.ValidateBytes(schema, e.Payload); err != nil {
		if artifactType == "review-dispatch" && modelDriftOnly(err) {
			return e, SkipModelDrift
		}
		return e, SkipSchema
	}
	return e, ""
}

type dispatchPayload struct {
	Command       string `json:"command"`
	CorrelationID string `json:"correlation_id"`
	InputContext  struct {
		Kind     string `json:"kind"`
		PRNumber int    `json:"pr_number"`
		HeadSHA  string `json:"head_sha"`
	} `json:"input_context"`
	Runs []struct {
		RunID               string `json:"run_id"`
		Agent               string `json:"agent"`
		Provider            string `json:"provider"`
		ModelID             string `json:"model_id"`
		RequestedModel      string `json:"requested_model"`
		ResolvedParentModel string `json:"resolved_parent_model"`
	} `json:"runs"`
	Findings []struct {
		Severity    string   `json:"severity"`
		Category    string   `json:"category"`
		Description string   `json:"description"`
		File        string   `json:"file"`
		Line        int      `json:"line"`
		RunIDs      []string `json:"run_ids"`
		// Action and Effort are the finding's verdict (review-dispatch
		// 1.1.0, finding-action-verdict); empty in 1.0.0 artifacts.
		Action string `json:"action"`
		Effort string `json:"effort"`
	} `json:"findings"`
}

// ReadDispatch returns the findings of a council dispatch artifact
// for a PR in repo, attributed to the runs that raised them. A
// non-empty reason means the artifact was skipped. Findings that name
// an unknown run keep their known reviewers and are counted in skips.
func ReadDispatch(path string, data []byte, repo, owner string, s *Schemas) ([]Row, Skips, string) {
	e, reason := readEnvelope(data, "review-dispatch", s.Dispatch)
	drift := reason == SkipModelDrift
	if reason != "" && !drift {
		return nil, nil, reason
	}
	var p dispatchPayload
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return nil, nil, SkipSchema
	}
	if p.Command != "review-council" || p.InputContext.Kind != "pr" {
		return nil, nil, SkipNotPRCouncil
	}
	if repo == "" {
		return nil, nil, SkipNoRepo
	}
	if !inOwner(repo, owner) {
		return nil, nil, SkipOwner
	}
	runs := map[string]Reviewer{}
	for _, r := range p.Runs {
		// A run on the host's model records it only as the resolved
		// parent model. That and the requested model are
		// provider/model; model_id leaves the provider out.
		model := r.ModelID
		if model == "" {
			model = stripProvider(firstNonEmpty(r.ResolvedParentModel, r.RequestedModel))
		}
		runs[r.RunID] = Reviewer{Agent: r.Agent, Model: model, Provider: r.Provider}
	}
	skips := Skips{}
	if drift {
		skips[SkipModelDrift]++
	}
	rows := make([]Row, 0, len(p.Findings))
	for _, f := range p.Findings {
		row := Row{
			CorrelationID: p.CorrelationID,
			Repo:          repo,
			PR:            p.InputContext.PRNumber,
			HeadSHA:       p.InputContext.HeadSHA,
			Dispatched:    e.Timestamp,
			Severity:      f.Severity,
			Category:      f.Category,
			File:          f.File,
			Line:          f.Line,
			Description:   f.Description,
			Action:        f.Action,
			Effort:        f.Effort,
			Dispatch:      path,
		}
		for _, id := range f.RunIDs {
			r, ok := runs[id]
			if !ok {
				skips[SkipUnknownRunIDs]++
				continue
			}
			row.Reviewers = append(row.Reviewers, r)
		}
		row.Key = RowKey(row)
		rows = append(rows, row)
	}
	return rows, skips, ""
}

// triageRecord is one feedback-triage artifact.
type triageRecord struct {
	Path    string
	Repo    string
	PR      int
	Written time.Time
	// DispatchID is the correlation id of the council dispatch the
	// round answers (feedback-triage 1.2.0); empty when unknown.
	DispatchID string
	Items      []triageItem
}

type triageItem struct {
	ThreadID         string `json:"thread_id"`
	Reviewer         string `json:"reviewer"`
	ReviewerRole     string `json:"reviewer_role"`
	Classification   string `json:"classification"`
	File             string `json:"file"`
	Line             int    `json:"line"`
	Decision         string `json:"decision"`
	CommitSHA        string `json:"commit_sha"`
	FiledIssueNumber int    `json:"filed_issue_number"`
	FiledIssueURL    string `json:"filed_issue_url"`
}

var prURL = regexp.MustCompile(`^https://github\.com/([^/]+/[^/]+)/pull/(\d+)`)
var issueURL = regexp.MustCompile(`^https://github\.com/([^/]+/[^/]+)/issues/(\d+)`)

// ReadTriage parses a feedback-triage artifact. A non-empty reason
// means it was skipped.
func ReadTriage(path string, data []byte, owner string, s *Schemas) (*triageRecord, string) {
	e, reason := readEnvelope(data, "feedback-triage", s.Triage)
	if reason != "" {
		return nil, reason
	}
	var p struct {
		PRNumber   int          `json:"pr_number"`
		PRURL      string       `json:"pr_url"`
		DispatchID string       `json:"dispatch_correlation_id"`
		Items      []triageItem `json:"items"`
	}
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return nil, SkipSchema
	}
	m := prURL.FindStringSubmatch(p.PRURL)
	if m == nil {
		return nil, SkipNoRepo
	}
	if !inOwner(m[1], owner) {
		return nil, SkipOwner
	}
	return &triageRecord{
		Path: path, Repo: m[1], PR: p.PRNumber, Written: e.Timestamp,
		DispatchID: p.DispatchID, Items: p.Items,
	}, ""
}

// filedIssue returns the repo and number of the issue an item filed.
func (it triageItem) filedIssue(defaultRepo string) (string, int) {
	if m := issueURL.FindStringSubmatch(it.FiledIssueURL); m != nil {
		n, _ := strconv.Atoi(m[2])
		return m[1], n
	}
	if it.FiledIssueNumber > 0 {
		return defaultRepo, it.FiledIssueNumber
	}
	return "", 0
}

// inOwner reports whether repo (owner/name) belongs to owner; an
// empty owner admits every repo.
func inOwner(repo, owner string) bool {
	if owner == "" {
		return true
	}
	o, _, _ := strings.Cut(repo, "/")
	return strings.EqualFold(o, owner)
}

var remoteRepo = regexp.MustCompile(`github\.com[:/]([^/]+/[^/]+?)(\.git)?/?$`)

// RepoFromRemote returns owner/name from a GitHub remote URL.
func RepoFromRemote(url string) string {
	m := remoteRepo.FindStringSubmatch(strings.TrimSpace(url))
	if m == nil {
		return ""
	}
	return m[1]
}

// ProvenanceFile is where a telemetry store keeps a copied checkout's
// origin, relative to the checkout (fleet telemetry proposal, section 4).
const ProvenanceFile = ".uf/provenance.json"

var ownerRepo = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// RepoFromProvenance returns owner/name from a checkout's
// .uf/provenance.json: its owner_repo field, else its remote_url.
// It returns "" when the file is missing, unreadable or names no repo.
func RepoFromProvenance(checkout string) string {
	data, err := os.ReadFile(filepath.Join(checkout, ProvenanceFile))
	if err != nil {
		return ""
	}
	var p struct {
		OwnerRepo string `json:"owner_repo"`
		RemoteURL string `json:"remote_url"`
	}
	if json.Unmarshal(data, &p) != nil {
		return ""
	}
	if r := strings.TrimSpace(p.OwnerRepo); ownerRepo.MatchString(r) {
		return r
	}
	return RepoFromRemote(p.RemoteURL)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// stripProvider drops the provider segment of a provider/model name.
func stripProvider(m string) string {
	if _, rest, ok := strings.Cut(m, "/"); ok && rest != "" {
		return rest
	}
	return m
}
