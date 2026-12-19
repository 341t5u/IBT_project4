package order

import "errors"

var ErrNotFound = errors.New("order not found")

type Item struct {
    DishID      int `json:"dish_id"`
    Quantity    int `json:"quantity"`
    PriceSantim int `json:"price_santim"`
}

type Order struct {
    ID             string `json:"id"`
    Items          []Item `json:"items"`
    DeliveryArea   string `json:"delivery_area"`
    SubtotalSantim int    `json:"subtotal_santim"`
    ServiceSantim  int    `json:"service_santim"`
    DeliverySantim int    `json:"delivery_santim"`
    TotalSantim    int    `json:"total_santim"`
}

type Store interface {
    Create(order Order) (Order, error)
    ByID(id string) (Order, error)
}