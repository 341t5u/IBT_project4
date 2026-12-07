package main

import (
	"errors"
	"fmt"

	"Day53_m4/internal/delivery"
	"Day53_m4/internal/menu"
	"Day53_m4/internal/order"
)

func main() {

    dishes := menu.Menu()

    // 1. Valid order
    validOrder := order.Order{
        Area: "Bole",
    }

    validOrder.AddItem(dishes[0])
    validOrder.AddItem(dishes[1])

    total, err := validOrder.TotalSantim()

    if err != nil {
        fmt.Println("Error:", err)
    } else {
        fmt.Println("Valid order total:", total, "santim")
    }

    // 2. Empty order
    emptyOrder := order.Order{
        Area: "Bole",
    }

    _, err = emptyOrder.TotalSantim()

    if errors.Is(err, order.ErrEmptyOrder) {
        fmt.Println("Invalid order: You must add at least one dish.")
    }

    // 3. Unserved delivery area
    invalidAreaOrder := order.Order{
        Area: "Ayat",
    }

    invalidAreaOrder.AddItem(dishes[0])

    _, err = invalidAreaOrder.TotalSantim()

    if errors.Is(err, delivery.ErrUnservedArea) {
        fmt.Println("Invalid order: Sorry, we don't deliver to Ayat.")
    }
}