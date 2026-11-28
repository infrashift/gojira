package jiraclient

import (
	"context"
	"encoding/json"
	"math"
	"strings"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
)

// Default custom field IDs of a new Jira Cloud site. Field discovery or
// config overrides replace them.
const (
	DefaultStoryPointsField = "customfield_10016"
	DefaultSprintField      = "customfield_10020"
	maxCustomFields         = 512
)

// FieldMap maps logical fields to the Jira custom field IDs of one site.
type FieldMap struct {
	StoryPoints string `json:"story_points"`
	Sprint      string `json:"sprint"`
}

func (m FieldMap) withDefaults() FieldMap {
	assert.That(DefaultStoryPointsField != "", "default story points field must be set")
	out := FieldMap{StoryPoints: strings.TrimSpace(m.StoryPoints), Sprint: strings.TrimSpace(m.Sprint)}
	if out.StoryPoints == "" {
		out.StoryPoints = DefaultStoryPointsField
	}
	if out.Sprint == "" {
		out.Sprint = DefaultSprintField
	}
	assert.That(out.StoryPoints != "" && out.Sprint != "", "field map must hold IDs")
	return out
}

// MatchFields finds story point and sprint field IDs by name in fields.
// An empty entry means that no field matched.
func MatchFields(fields []Field) FieldMap {
	storyPointNames := []string{"Story point estimate", "Story Points", "Story points"}
	assert.That(len(storyPointNames) > 0, "story point names must not be empty")
	var out FieldMap
	best := len(storyPointNames)
	for _, f := range fields {
		if !f.Custom {
			continue
		}
		name := strings.TrimSpace(f.Name)
		for rank, want := range storyPointNames {
			if rank < best && strings.EqualFold(name, want) {
				out.StoryPoints, best = f.ID, rank
			}
		}
		if out.Sprint == "" && strings.EqualFold(name, "Sprint") {
			out.Sprint = f.ID
		}
	}
	assert.That(best <= len(storyPointNames), "best rank must stay in range")
	return out
}

// DiscoverFields reads the field list and sets matched custom field IDs.
// Explicit IDs from config win, so pass keep=true to skip entries that config set.
func (c *Client) DiscoverFields(ctx context.Context, keep FieldMap) (FieldMap, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	fields, err := c.ListFields(ctx)
	if err != nil {
		return c.fields, err
	}
	found := MatchFields(fields)
	if strings.TrimSpace(keep.StoryPoints) != "" {
		found.StoryPoints = keep.StoryPoints
	}
	if strings.TrimSpace(keep.Sprint) != "" {
		found.Sprint = keep.Sprint
	}
	c.SetFields(found)
	assert.That(c.fields.StoryPoints != "", "story points field must stay set")
	return c.fields, nil
}

// searchFields returns the fields that list views request from search.
func (c *Client) searchFields() []string {
	assert.That(c != nil, "client must not be nil")
	out := []string{
		"summary", "status", "priority", "issuetype", "project", "assignee", "reporter",
		"parent", "labels", "created", "updated", "duedate", "resolution",
		c.fields.StoryPoints, c.fields.Sprint,
	}
	assert.That(len(out) == 15, "search field list must hold 15 entries")
	return out
}

// decorate copies story points and sprints from custom fields into typed fields.
func (c *Client) decorate(issues []Issue) {
	assert.That(c != nil, "client must not be nil")
	assert.That(c.fields.StoryPoints != "", "story points field must be set")
	for i := range issues {
		f := &issues[i].Fields
		f.StoryPoints = f.CustomNumber(c.fields.StoryPoints)
		f.Sprints = f.CustomSprints(c.fields.Sprint)
	}
}

// CustomNumber returns the numeric value of a custom field, or 0.
func (f IssueFields) CustomNumber(id string) float64 {
	assert.That(len(f.Custom) <= maxCustomFields, "custom fields must stay bounded")
	raw, ok := f.Custom[id]
	if !ok || len(raw) == 0 {
		return 0
	}
	var n float64
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0
	}
	assert.That(!math.IsNaN(n), "number must not be NaN")
	return n
}

// CustomSprints returns the sprints held in a sprint custom field.
func (f IssueFields) CustomSprints(id string) []Sprint {
	assert.That(len(f.Custom) <= maxCustomFields, "custom fields must stay bounded")
	raw, ok := f.Custom[id]
	if !ok || len(raw) == 0 {
		return nil
	}
	var out []Sprint
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	assert.That(out != nil || len(raw) > 0, "decoded sprints must come from data")
	return out
}

// UnmarshalJSON decodes the known fields and keeps custom fields for lookup.
func (f *IssueFields) UnmarshalJSON(data []byte) error {
	assert.That(f != nil, "fields pointer must not be nil")
	type plain IssueFields
	var known plain
	if err := json.Unmarshal(data, &known); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	*f = IssueFields(known)
	f.Custom = make(map[string]json.RawMessage, 8)
	for k, v := range all {
		if strings.HasPrefix(k, "customfield_") && len(f.Custom) < maxCustomFields && string(v) != "null" {
			f.Custom[k] = v
		}
	}
	assert.That(len(f.Custom) <= maxCustomFields, "custom fields must stay bounded")
	return nil
}
