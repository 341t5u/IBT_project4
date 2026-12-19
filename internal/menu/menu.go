package menu

import "errors"
var ErrNotFound = errors.New("Dish Not Found")

type Dish struct {
	ID int `json:"id"`
	Name string `json:"name"`
	PriceSantim int `json:"price_santim"`
	IsFasting bool `json:"is_fasting"`

}
type DishReader interface {
	All() []Dish
	ByID(id int)(Dish, error)

}
