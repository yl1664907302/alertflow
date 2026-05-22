package identity

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	identitydomain "github.com/yl1664907302/alertflow/backend/internal/domain/identity"
)

const (
	RoleAdmin  = identitydomain.RoleAdmin
	RoleViewer = identitydomain.RoleViewer

	defaultAdminUsername = "admin"
	defaultAdminPassword = "AlertFlow@123456"
	sessionTTL           = 24 * time.Hour
)

var (
	ErrInvalidCredentials = errors.New("用户名或密码错误")
	ErrUnauthorized       = errors.New("未登录或登录已过期")
	ErrForbidden          = errors.New("权限不足")
	ErrUserNotFound       = errors.New("user not found")
	ErrGroupNotFound      = errors.New("user group not found")
)

type Repository interface {
	CountUsers(context.Context) (int, error)
	SaveUser(context.Context, identitydomain.User) (identitydomain.User, error)
	FindUserByUsername(context.Context, string) (identitydomain.User, bool, error)
	FindUserByID(context.Context, int64) (identitydomain.User, bool, error)
	ListUsers(context.Context) ([]identitydomain.User, error)
	SaveGroup(context.Context, identitydomain.Group) (identitydomain.Group, error)
	FindGroupByID(context.Context, int64) (identitydomain.Group, bool, error)
	ListGroups(context.Context) ([]identitydomain.Group, error)
	DeleteGroup(context.Context, int64) (bool, error)
	SetUserGroupIDs(context.Context, int64, []int64) error
}

type Service struct {
	repository Repository
	mu         sync.RWMutex
	sessions   map[string]Session
	now        func() time.Time
}

type UserInput struct {
	Username    string
	DisplayName string
	Role        string
	Password    string
	GroupIDs    []int64
}

type GroupInput struct {
	Name        string
	DisplayName string
	Description string
}

type Session struct {
	Token     string
	User      identitydomain.User
	ExpiresAt time.Time
}

func NewService(repository Repository) *Service {
	return &Service{
		repository: repository,
		sessions:   map[string]Session{},
		now:        func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) EnsureDefaultAdmin(ctx context.Context) error {
	count, err := s.repository.CountUsers(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	hash, err := hashPassword(defaultAdminPassword)
	if err != nil {
		return err
	}
	_, err = s.repository.SaveUser(ctx, identitydomain.User{
		Username:     defaultAdminUsername,
		DisplayName:  "系统管理员",
		Role:         RoleAdmin,
		PasswordHash: hash,
		Enabled:      true,
	})
	return err
}

func (s *Service) Login(ctx context.Context, username string, password string) (Session, error) {
	username = strings.TrimSpace(username)
	user, exists, err := s.repository.FindUserByUsername(ctx, username)
	if err != nil {
		return Session{}, err
	}
	if !exists || !user.Enabled || !verifyPassword(password, user.PasswordHash) {
		return Session{}, ErrInvalidCredentials
	}
	token, err := generateToken()
	if err != nil {
		return Session{}, err
	}
	session := Session{
		Token:     token,
		User:      sanitizeUser(user),
		ExpiresAt: s.now().Add(sessionTTL),
	}
	s.mu.Lock()
	s.sessions[token] = session
	s.mu.Unlock()
	return session, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (identitydomain.User, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return identitydomain.User{}, ErrUnauthorized
	}
	s.mu.RLock()
	session, exists := s.sessions[token]
	s.mu.RUnlock()
	if !exists || !session.ExpiresAt.After(s.now()) {
		return identitydomain.User{}, ErrUnauthorized
	}
	user, exists, err := s.repository.FindUserByID(ctx, session.User.ID)
	if err != nil {
		return identitydomain.User{}, err
	}
	if !exists || !user.Enabled {
		return identitydomain.User{}, ErrUnauthorized
	}
	return sanitizeUser(user), nil
}

func (s *Service) Logout(_ context.Context, token string) {
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
}

func (s *Service) ListUsers(ctx context.Context) ([]identitydomain.User, error) {
	items, err := s.repository.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	for index := range items {
		items[index] = sanitizeUser(items[index])
	}
	return items, nil
}

func (s *Service) CreateUser(ctx context.Context, input UserInput) (identitydomain.User, error) {
	username := strings.TrimSpace(input.Username)
	if err := identitydomain.ValidateUsername(username); err != nil {
		return identitydomain.User{}, err
	}
	role := identitydomain.NormalizeRole(input.Role)
	if err := identitydomain.ValidateRole(role); err != nil {
		return identitydomain.User{}, err
	}
	hash, err := hashPassword(input.Password)
	if err != nil {
		return identitydomain.User{}, err
	}
	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" {
		displayName = username
	}
	user, err := s.repository.SaveUser(ctx, identitydomain.User{
		Username:     username,
		DisplayName:  displayName,
		Role:         role,
		PasswordHash: hash,
		Enabled:      true,
	})
	if err != nil {
		return identitydomain.User{}, err
	}
	if err := s.repository.SetUserGroupIDs(ctx, user.ID, input.GroupIDs); err != nil {
		return identitydomain.User{}, err
	}
	user, _, err = s.repository.FindUserByID(ctx, user.ID)
	if err != nil {
		return identitydomain.User{}, err
	}
	return sanitizeUser(user), nil
}

func (s *Service) SetUserEnabled(ctx context.Context, id int64, enabled bool) (identitydomain.User, error) {
	user, exists, err := s.repository.FindUserByID(ctx, id)
	if err != nil {
		return identitydomain.User{}, err
	}
	if !exists {
		return identitydomain.User{}, ErrUserNotFound
	}
	user.Enabled = enabled
	user, err = s.repository.SaveUser(ctx, user)
	if err != nil {
		return identitydomain.User{}, err
	}
	return sanitizeUser(user), nil
}

func (s *Service) ResetPassword(ctx context.Context, id int64, password string) error {
	user, exists, err := s.repository.FindUserByID(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return ErrUserNotFound
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	user.PasswordHash = hash
	_, err = s.repository.SaveUser(ctx, user)
	return err
}

func (s *Service) SetUserGroups(ctx context.Context, id int64, groupIDs []int64) (identitydomain.User, error) {
	if _, exists, err := s.repository.FindUserByID(ctx, id); err != nil {
		return identitydomain.User{}, err
	} else if !exists {
		return identitydomain.User{}, ErrUserNotFound
	}
	if err := s.repository.SetUserGroupIDs(ctx, id, groupIDs); err != nil {
		return identitydomain.User{}, err
	}
	user, _, err := s.repository.FindUserByID(ctx, id)
	if err != nil {
		return identitydomain.User{}, err
	}
	return sanitizeUser(user), nil
}

func (s *Service) ListGroups(ctx context.Context) ([]identitydomain.Group, error) {
	return s.repository.ListGroups(ctx)
}

func (s *Service) CreateGroup(ctx context.Context, input GroupInput) (identitydomain.Group, error) {
	group := normalizeGroupInput(input)
	if err := identitydomain.ValidateGroupName(group.Name); err != nil {
		return identitydomain.Group{}, err
	}
	return s.repository.SaveGroup(ctx, group)
}

func (s *Service) UpdateGroup(ctx context.Context, id int64, input GroupInput) (identitydomain.Group, error) {
	existing, exists, err := s.repository.FindGroupByID(ctx, id)
	if err != nil {
		return identitydomain.Group{}, err
	}
	if !exists {
		return identitydomain.Group{}, ErrGroupNotFound
	}
	next := normalizeGroupInput(input)
	if next.Name == "" {
		next.Name = existing.Name
	}
	if err := identitydomain.ValidateGroupName(next.Name); err != nil {
		return identitydomain.Group{}, err
	}
	next.ID = id
	return s.repository.SaveGroup(ctx, next)
}

func (s *Service) DeleteGroup(ctx context.Context, id int64) error {
	deleted, err := s.repository.DeleteGroup(ctx, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrGroupNotFound
	}
	return nil
}

func sanitizeUser(user identitydomain.User) identitydomain.User {
	user.PasswordHash = ""
	return user
}

func normalizeGroupInput(input GroupInput) identitydomain.Group {
	name := strings.TrimSpace(input.Name)
	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" {
		displayName = name
	}
	return identitydomain.Group{
		Name:        name,
		DisplayName: displayName,
		Description: strings.TrimSpace(input.Description),
	}
}

func generateToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
