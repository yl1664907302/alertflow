package memory

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/domain/identity"
)

type IdentityRepository struct {
	mu          sync.RWMutex
	nextUserID  int64
	nextGroupID int64
	users       map[int64]identity.User
	usernames   map[string]int64
	groups      map[int64]identity.Group
	groupNames  map[string]int64
	memberships map[int64]map[int64]struct{}
}

func NewIdentityRepository() *IdentityRepository {
	return &IdentityRepository{
		nextUserID:  1,
		nextGroupID: 1,
		users:       map[int64]identity.User{},
		usernames:   map[string]int64{},
		groups:      map[int64]identity.Group{},
		groupNames:  map[string]int64{},
		memberships: map[int64]map[int64]struct{}{},
	}
}

func (r *IdentityRepository) CountUsers(_ context.Context) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.users), nil
}

func (r *IdentityRepository) SaveUser(_ context.Context, item identity.User) (identity.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	if item.ID == 0 {
		if _, exists := r.usernames[item.Username]; exists {
			return identity.User{}, fmt.Errorf("username already exists")
		}
		item.ID = r.nextUserID
		r.nextUserID++
		item.CreatedAt = now
	} else if existing, exists := r.users[item.ID]; exists {
		if existing.Username != item.Username {
			if _, exists := r.usernames[item.Username]; exists {
				return identity.User{}, fmt.Errorf("username already exists")
			}
			delete(r.usernames, existing.Username)
		}
		item.CreatedAt = existing.CreatedAt
		if item.PasswordHash == "" {
			item.PasswordHash = existing.PasswordHash
		}
	} else {
		return identity.User{}, fmt.Errorf("user not found")
	}
	item.UpdatedAt = now
	r.users[item.ID] = item
	r.usernames[item.Username] = item.ID
	return r.hydrateUserLocked(item), nil
}

func (r *IdentityRepository) FindUserByUsername(_ context.Context, username string) (identity.User, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, exists := r.usernames[username]
	if !exists {
		return identity.User{}, false, nil
	}
	return r.hydrateUserLocked(r.users[id]), true, nil
}

func (r *IdentityRepository) FindUserByID(_ context.Context, id int64) (identity.User, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, exists := r.users[id]
	if !exists {
		return identity.User{}, false, nil
	}
	return r.hydrateUserLocked(item), true, nil
}

func (r *IdentityRepository) ListUsers(_ context.Context) ([]identity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]identity.User, 0, len(r.users))
	for _, item := range r.users {
		items = append(items, r.hydrateUserLocked(item))
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Username < items[j].Username
	})
	return items, nil
}

func (r *IdentityRepository) SaveGroup(_ context.Context, item identity.Group) (identity.Group, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	if item.ID == 0 {
		if _, exists := r.groupNames[item.Name]; exists {
			return identity.Group{}, fmt.Errorf("group name already exists")
		}
		item.ID = r.nextGroupID
		r.nextGroupID++
		item.CreatedAt = now
	} else if existing, exists := r.groups[item.ID]; exists {
		if existing.Name != item.Name {
			if _, exists := r.groupNames[item.Name]; exists {
				return identity.Group{}, fmt.Errorf("group name already exists")
			}
			delete(r.groupNames, existing.Name)
		}
		item.CreatedAt = existing.CreatedAt
	} else {
		return identity.Group{}, fmt.Errorf("group not found")
	}
	item.UpdatedAt = now
	r.groups[item.ID] = item
	r.groupNames[item.Name] = item.ID
	return item, nil
}

func (r *IdentityRepository) FindGroupByID(_ context.Context, id int64) (identity.Group, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, exists := r.groups[id]
	return item, exists, nil
}

func (r *IdentityRepository) ListGroups(_ context.Context) ([]identity.Group, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]identity.Group, 0, len(r.groups))
	for _, item := range r.groups {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})
	return items, nil
}

func (r *IdentityRepository) DeleteGroup(_ context.Context, id int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, exists := r.groups[id]
	if !exists {
		return false, nil
	}
	delete(r.groups, id)
	delete(r.groupNames, item.Name)
	for userID := range r.memberships {
		delete(r.memberships[userID], id)
	}
	return true, nil
}

func (r *IdentityRepository) SetUserGroupIDs(_ context.Context, userID int64, groupIDs []int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.users[userID]; !exists {
		return fmt.Errorf("user not found")
	}
	next := map[int64]struct{}{}
	for _, groupID := range groupIDs {
		if _, exists := r.groups[groupID]; !exists {
			return fmt.Errorf("group not found")
		}
		next[groupID] = struct{}{}
	}
	r.memberships[userID] = next
	return nil
}

func (r *IdentityRepository) hydrateUserLocked(item identity.User) identity.User {
	item.Groups = nil
	for groupID := range r.memberships[item.ID] {
		if group, exists := r.groups[groupID]; exists {
			item.Groups = append(item.Groups, group)
		}
	}
	sort.Slice(item.Groups, func(i, j int) bool {
		return item.Groups[i].Name < item.Groups[j].Name
	})
	return item
}
