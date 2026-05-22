package keys

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"

	"github.com/yl1664907302/alertflow/backend/internal/domain/alert"
)

type Templates struct {
	Dedup string `json:"dedup_key"`
	Group string `json:"group_key"`
	Storm string `json:"storm_key"`
}

type Result struct {
	Dedup    string `json:"dedup_key"`
	DedupRaw string `json:"dedup_key_raw"`
	Group    string `json:"group_key"`
	GroupRaw string `json:"group_key_raw"`
	Storm    string `json:"storm_key"`
	StormRaw string `json:"storm_key_raw"`
}

var placeholderPattern = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.]+)\s*\}\}`)

func Generate(event alert.Event, templates Templates) (Result, error) {
	result := Result{
		DedupRaw: render(templates.Dedup, event),
		GroupRaw: render(templates.Group, event),
		StormRaw: render(templates.Storm, event),
	}
	if result.DedupRaw == "" {
		return Result{}, fmt.Errorf("dedup key rendered empty")
	}
	if result.GroupRaw == "" {
		return Result{}, fmt.Errorf("group key rendered empty")
	}
	if result.StormRaw == "" {
		return Result{}, fmt.Errorf("storm key rendered empty")
	}
	result.Dedup = hash(result.DedupRaw)
	result.Group = hash(result.GroupRaw)
	result.Storm = hash(result.StormRaw)
	return result, nil
}

func render(template string, event alert.Event) string {
	rendered := placeholderPattern.ReplaceAllStringFunc(template, func(match string) string {
		groups := placeholderPattern.FindStringSubmatch(match)
		if len(groups) != 2 {
			return ""
		}
		return lookup(groups[1], event)
	})
	return strings.Trim(rendered, "| ")
}

func lookup(path string, event alert.Event) string {
	switch path {
	case "namespace":
		return event.Namespace
	case "provider":
		return event.Provider
	case "source":
		return event.Source
	case "event_kind":
		return event.EventKind
	case "alert_name":
		return event.AlertName
	case "status":
		return event.Status
	case "severity":
		return event.Severity
	case "summary":
		return event.Summary
	case "description":
		return event.Description
	case "fingerprint":
		return event.Fingerprint
	}
	if strings.HasPrefix(path, "labels.") {
		return event.Labels[strings.TrimPrefix(path, "labels.")]
	}
	if strings.HasPrefix(path, "annotations.") {
		return event.Annotations[strings.TrimPrefix(path, "annotations.")]
	}
	if strings.HasPrefix(path, "custom.") {
		return event.Custom[strings.TrimPrefix(path, "custom.")]
	}
	return ""
}

func hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return "sha256:" + hex.EncodeToString(sum[:])
}
