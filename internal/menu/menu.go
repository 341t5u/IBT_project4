package menu

type Dish struct {
	Name        string
	PriceSantim int
	IsFasting   bool
}

func Menu() []Dish {
	return []Dish{
		{Name: "Doro Wot", PriceSantim: 35000, IsFasting: false},
		{Name: "Shiro", PriceSantim: 18000, IsFasting: true},
		{Name: "Tibs", PriceSantim: 40000, IsFasting: false},
		{Name: "Misir Wot", PriceSantim: 15000, IsFasting: true},
		{Name: "Kitfo", PriceSantim: 45000, IsFasting: false},
		{Name: "Fasting Firfir", PriceSantim: 20000, IsFasting: true},
		{Name: "Beyaynet", PriceSantim: 25000, IsFasting: true},
		{Name: "Pasta", PriceSantim: 22000, IsFasting: false},
	}
}