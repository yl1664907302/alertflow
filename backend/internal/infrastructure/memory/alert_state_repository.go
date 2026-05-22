package memory

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/domain/alertstate"
)

type AlertStateRepository struct {
	mu          sync.RWMutex
	nextID      int64
	nextAction  int64
	items       map[string]alertstate.State
	actionItems []alertstate.Action
}

func NewAlertStateRepository() *AlertStateRepository {
	return &AlertStateRepository{items: map[string]alertstate.State{}}
}

func (r *AlertStateRepository) UpsertEvent(_ context.Context, item alertstate.State) (alertstate.State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	key := alertStateKey(item.Namespace, item.DedupKey)
	existing, exists := r.items[key]
	if !exists {
		r.nextID++
		existing = alertstate.State{
			ID:        r.nextID,
			Namespace: item.Namespace,
			DedupKey:  item.DedupKey,
			CreatedAt: now,
		}
	}
	if item.Status != "" {
		existing.Status = item.Status
	}
	if existing.Status == "" {
		existing.Status = alertstate.StatusActive
	}
	if !item.LastEventAt.IsZero() && item.LastEventAt.After(existing.LastEventAt) {
		existing.LastEventAt = item.LastEventAt
	}
	existing.UpdatedAt = now
	r.items[key] = existing
	return existing, nil
}

func (r *AlertStateRepository) Acknowledge(_ context.Context, namespaceName string, dedupKey string, actor alertstate.Actor, at time.Time) (alertstate.State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := alertStateKey(namespaceName, dedupKey)
	item, exists := r.items[key]
	if !exists {
		r.nextID++
		item = alertstate.State{
			ID:        r.nextID,
			Namespace: namespaceName,
			DedupKey:  dedupKey,
			Status:    alertstate.StatusActive,
			CreatedAt: at,
		}
	}
	item.Acknowledged = true
	item.AcknowledgedByUserID = actor.UserID
	item.AcknowledgedByName = alertstate.ActorName(actor)
	item.AcknowledgedAt = &at
	item.UpdatedAt = at
	r.items[key] = item
	return item, nil
}

func (r *AlertStateRepository) Unacknowledge(_ context.Context, namespaceName string, dedupKey string, _ alertstate.Actor, at time.Time) (alertstate.State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := alertStateKey(namespaceName, dedupKey)
	item, exists := r.items[key]
	if !exists {
		r.nextID++
		item = alertstate.State{
			ID:        r.nextID,
			Namespace: namespaceName,
			DedupKey:  dedupKey,
			Status:    alertstate.StatusActive,
			CreatedAt: at,
		}
	}
	item.Acknowledged = false
	item.AcknowledgedByUserID = 0
	item.AcknowledgedByName = ""
	item.AcknowledgedAt = nil
	item.UpdatedAt = at
	r.items[key] = item
	return item, nil
}

func (r *AlertStateRepository) ListByDedupKeys(_ context.Context, namespaceName string, dedupKeys []string) (map[string]alertstate.State, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	wanted := map[string]struct{}{}
	for _, dedupKey := range dedupKeys {
		dedupKey = strings.TrimSpace(dedupKey)
		if dedupKey != "" {
			wanted[dedupKey] = struct{}{}
		}
	}
	items := map[string]alertstate.State{}
	for dedupKey := range wanted {
		if item, exists := r.items[alertStateKey(namespaceName, dedupKey)]; exists {
			items[dedupKey] = item
		}
	}
	return items, nil
}

func (r *AlertStateRepository) ListCurrent(_ context.Context, query alertstate.Query) ([]alertstate.State, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]alertstate.State, 0, len(r.items))
	for _, item := range r.items {
		if query.Namespace != "" && item.Namespace != query.Namespace {
			continue
		}
		if query.Status != "" && item.Status != query.Status {
			continue
		}
		if query.Acknowledged != nil && item.Acknowledged != *query.Acknowledged {
			continue
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if !items[i].LastEventAt.Equal(items[j].LastEventAt) {
			return items[i].LastEventAt.After(items[j].LastEventAt)
		}
		return items[i].ID > items[j].ID
	})
	if query.Limit > 0 && len(items) > query.Limit {
		items = items[:query.Limit]
	}
	return items, nil
}

func (r *AlertStateRepository) ListNamespaceSummary(_ context.Context) ([]alertstate.NamespaceSummary, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	summaryByNamespace := map[string]alertstate.NamespaceSummary{}
	for _, item := range r.items {
		summary := summaryByNamespace[item.Namespace]
		summary.Namespace = item.Namespace
		summary.Total++
		if item.Status == alertstate.StatusResolved {
			summary.Resolved++
		} else {
			summary.Active++
		}
		if item.Acknowledged {
			summary.Acknowledged++
		} else {
			summary.Unacknowledged++
		}
		if item.LastEventAt.After(summary.LastEventAt) {
			summary.LastEventAt = item.LastEventAt
		}
		summaryByNamespace[item.Namespace] = summary
	}
	items := make([]alertstate.NamespaceSummary, 0, len(summaryByNamespace))
	for _, item := range summaryByNamespace {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Active != items[j].Active {
			return items[i].Active > items[j].Active
		}
		if items[i].Total != items[j].Total {
			return items[i].Total > items[j].Total
		}
		return items[i].Namespace < items[j].Namespace
	})
	return items, nil
}

func (r *AlertStateRepository) RecordAction(_ context.Context, item alertstate.Action) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextAction++
	item.ID = r.nextAction
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	r.actionItems = append(r.actionItems, item)
	return nil
}

func alertStateKey(namespaceName string, dedupKey string) string {
	return namespaceName + "\x00" + dedupKey
}
