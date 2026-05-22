package identity

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	RoleAdmin  = "admin"
	RoleViewer = "viewer"
)

var loginNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{2,63}$`)

type User struct {
	ID           int64
	Username     string
	DisplayName  string
	Role         string
	PasswordHash string
	Enabled      bool
	Groups       []Group
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Group struct {
	ID          int64
	Name        string
	DisplayName string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NormalizeRole(role string) string {
	role = strings.TrimSpace(role)
	if role == "" {
		return RoleViewer
	}
	return role
}

func ValidateRole(role string) error {
	switch role {
	case RoleAdmin, RoleViewer:
		return nil
	default:
		return fmt.Errorf("unsupported role %q", role)
	}
}

func ValidateUsername(username string) error {
	username = strings.TrimSpace(username)
	if !loginNamePattern.MatchString(username) {
		return fmt.Errorf("username must be 3-64 chars and use letters, numbers, dots, underscores, or hyphens")
	}
	return nil
}

func ValidateGroupName(name string) error {
	name = strings.TrimSpace(name)
	if !loginNamePattern.MatchString(name) {
		return fmt.Errorf("group name must be 3-64 chars and use letters, numbers, dots, underscores, or hyphens")
	}
	return nil
}
