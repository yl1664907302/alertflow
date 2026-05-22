package memory

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/domain/message"
)

type MessageRepository struct {
	mu     sync.RWMutex
	nextID int64
	items  []message.Message
}

func NewMessageRepository() *MessageRepository {
	return &MessageRepository{}
}

func (r *MessageRepository) Save(_ context.Context, item message.Message) (message.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	item.ID = r.nextID
	r.items = append(r.items, item)
	return item, nil
}

func (r *MessageRepository) ListRecent(_ context.Context, namespaceName string, limit int, timeFields ...string) ([]message.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	timeField := message.TimeFieldReceived
	if len(timeFields) > 0 {
		timeField = message.NormalizeTimeField(timeFields[0])
	}
	matches := make([]message.Message, 0, len(r.items))
	for _, item := range r.items {
		if item.Namespace == namespaceName {
			matches = append(matches, item)
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		left := matches[i].TimeForField(timeField)
		right := matches[j].TimeForField(timeField)
		if !left.Equal(right) {
			return left.After(right)
		}
		return matches[i].ID > matches[j].ID
	})
	if len(matches) > limit {
		matches = matches[:limit]
	}
	return matches, nil
}

func (r *MessageRepository) ListRecentByDedupKey(_ context.Context, namespaceName string, dedupKey string, since time.Time, limit int) ([]message.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	matches := make([]message.Message, 0, len(r.items))
	for _, item := range r.items {
		if item.Namespace == namespaceName && item.DedupKey == dedupKey && !item.ReceivedAt.Before(since) {
			matches = append(matches, item)
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if !matches[i].ReceivedAt.Equal(matches[j].ReceivedAt) {
			return matches[i].ReceivedAt.After(matches[j].ReceivedAt)
		}
		return matches[i].ID > matches[j].ID
	})
	if limit <= 0 {
		return matches, nil
	}
	if len(matches) > limit {
		matches = matches[:limit]
	}
	return matches, nil
}

func (r *MessageRepository) StatsSince(_ context.Context, namespaceName string, since time.Time) (message.Stats, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var stats message.Stats
	for _, item := range r.items {
		if item.Namespace != namespaceName || item.ReceivedAt.Before(since) {
			continue
		}
		stats.Received++
		if item.ParseStatus == message.ParseFailed {
			stats.Failed++
		}
	}
	return stats, nil
}

func (r *MessageRepository) ListNamespaceSummary(_ context.Context, namespaceName string) ([]message.NamespaceSummary, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	namespaceName = strings.TrimSpace(namespaceName)
	byNamespace := map[string]*message.NamespaceSummary{}
	for _, item := range r.items {
		if namespaceName != "" && item.Namespace != namespaceName {
			continue
		}
		summary := byNamespace[item.Namespace]
		if summary == nil {
			summary = &message.NamespaceSummary{Namespace: item.Namespace}
			byNamespace[item.Namespace] = summary
		}
		summary.Total++
		switch item.ParseStatus {
		case message.ParseSuccess:
			summary.Success++
		case message.ParseFailed:
			summary.Failed++
		}
		if item.Event != nil {
			switch item.Event.Status {
			case "firing":
				summary.Firing++
			case "resolved":
				summary.Resolved++
			}
		}
		if item.ReceivedAt.After(summary.LastReceivedAt) {
			summary.LastReceivedAt = item.ReceivedAt
		}
	}

	items := make([]message.NamespaceSummary, 0, len(byNamespace))
	for _, item := range byNamespace {
		items = append(items, *item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Total != items[j].Total {
			return items[i].Total > items[j].Total
		}
		return items[i].Namespace < items[j].Namespace
	})
	return items, nil
}
