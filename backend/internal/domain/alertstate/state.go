package alertstate

import (
	"strings"
	"time"
)

const (
	StatusActive   = "active"
	StatusResolved = "resolved"

	ActionAcknowledge   = "acknowledge"
	ActionUnacknowledge = "unacknowledge"
)

type Actor struct {
	UserID      int64
	Username    string
	DisplayName string
}

type State struct {
	ID                   int64
	Namespace            string
	DedupKey             string
	Status               string
	Acknowledged         bool
	AcknowledgedByUserID int64
	AcknowledgedByName   string
	AcknowledgedAt       *time.Time
	LastEventAt          time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type Action struct {
	ID          int64
	Namespace   string
	DedupKey    string
	Action      string
	ActorUserID int64
	ActorName   string
	CreatedAt   time.Time
}

type Query struct {
	Namespace    string
	Status       string
	Acknowledged *bool
	Limit        int
}

type NamespaceSummary struct {
	Namespace      string
	Total          int
	Active         int
	Resolved       int
	Acknowledged   int
	Unacknowledged int
	LastEventAt    time.Time
}

func NormalizeStatus(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), "resolved") {
		return StatusResolved
	}
	return StatusActive
}

func ActorName(actor Actor) string {
	if strings.TrimSpace(actor.DisplayName) != "" {
		return strings.TrimSpace(actor.DisplayName)
	}
	if strings.TrimSpace(actor.Username) != "" {
		return strings.TrimSpace(actor.Username)
	}
	return "system"
}
