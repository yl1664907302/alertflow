package memory

import (
	"context"
	"sync"

	"github.com/yl1664907302/alertflow/backend/internal/domain/namespace"
)

type NamespaceRepository struct {
	mu    sync.RWMutex
	items map[string]namespace.Namespace
}

func NewNamespaceRepository() *NamespaceRepository {
	return &NamespaceRepository{
		items: map[string]namespace.Namespace{},
	}
}

func (r *NamespaceRepository) Save(_ context.Context, item namespace.Namespace) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[item.Name] = item
	return nil
}

func (r *NamespaceRepository) FindByName(_ context.Context, name string) (namespace.Namespace, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, exists := r.items[name]
	return item, exists, nil
}

func (r *NamespaceRepository) List(_ context.Context) ([]namespace.Namespace, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]namespace.Namespace, 0, len(r.items))
	for _, item := range r.items {
		items = append(items, item)
	}
	return items, nil
}

func (r *NamespaceRepository) DeleteByName(_ context.Context, name string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.items[name]; !exists {
		return false, nil
	}
	delete(r.items, name)
	return true, nil
}
