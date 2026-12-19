package menu

type MemoryStore struct {
	dishes []Dish
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		dishes: []Dish{
			{
				ID:          1,
				Name:        "Doro Wat",
				PriceSantim: 18500,
				IsFasting:   false,
			},
			{
				ID:          2,
				Name:        "Shiro",
				PriceSantim: 12000,
				IsFasting:   true,
			},
			{
				ID:          3,
				Name:        "Tibs",
				PriceSantim: 25000,
				IsFasting:   false,
			},
			{
				ID:          4,
				Name:        "Misir Wat",
				PriceSantim: 14000,
				IsFasting:   true,
			},
		},
	}
}

func (m *MemoryStore) All() []Dish {
	return m.dishes
}

func (m *MemoryStore) ByID(id int) (Dish, error) {
	for _, dish := range m.dishes {
		if dish.ID == id {
			return dish, nil
		}
	}

	return Dish{}, ErrNotFound
}