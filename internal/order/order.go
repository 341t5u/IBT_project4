package order

import (
	"errors"
	"fmt"

	"Day53_m4/internal/delivery"
	"Day53_m4/internal/menu"
)

var ErrEmptyOrder = errors.New("order cannot be empty")

const (
    ServiceFeePercent             = 5
    FreeDeliveryThresholdSantim   = 50000
)

type Order struct {
    Items []menu.Dish
    Area  string

}

func (o *Order) AddItem(d menu.Dish) {
    o.Items = append(o.Items, d)
}

func (o Order) SubtotalSantim() int {
    subtotal := 0

    for _, item := range o.Items {
        subtotal += item.PriceSantim
    }

    return subtotal
}

func (o Order) TotalSantim() (int, error) {

    if len(o.Items) == 0 {
        return 0, ErrEmptyOrder
    }

    subtotal := o.SubtotalSantim()

    serviceFee := subtotal * 5 / 100

    deliveryFee, err := delivery.FeeSantim(o.Area)

    if err != nil {
        return 0, fmt.Errorf("calculate delivery fee: %w", err)
    }

    if subtotal >= 50000 {
        deliveryFee = 0
    }

    total := subtotal + serviceFee + deliveryFee

    return total, nil
}