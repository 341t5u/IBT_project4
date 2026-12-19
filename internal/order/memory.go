package order

import (
	"strconv"
	"sync"
	"sync/atomic"
)

type MemoryStore struct {
    mu     sync.RWMutex//mutex control simultaneously information input 
    orders map[string]Order//map have a key which is order ID and actual order information or value
    nextID atomic.Uint64//Every time a new customer places an order, it increases the number.
}

func NewMemoryStore() *MemoryStore {
    store := &MemoryStore{
        orders: make(map[string]Order),//make creates the map so we can start storing information
    }

    store.nextID.Store(1000)

    return store
}

func (m *MemoryStore) Create(newOrder Order) (Order, error) {
    newOrder.ID = strconv.FormatUint(
        m.nextID.Add(1),
        10,
    )

    m.mu.Lock()
    defer m.mu.Unlock()

    m.orders[newOrder.ID] = newOrder

    return newOrder, nil
}

func (m *MemoryStore) ByID(id string) (Order, error) {
    m.mu.RLock()
    defer m.mu.RUnlock()

    existingOrder, ok := m.orders[id]

    if !ok {
        return Order{}, ErrNotFound
    }

    return existingOrder, nil
}