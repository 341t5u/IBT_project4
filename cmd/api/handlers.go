package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"Day55_m4/internal/delivery"
	"Day55_m4/internal/menu"
	"Day55_m4/internal/order"
)

type application struct {
    store  menu.DishReader
    orders order.Store
}

func (app *application) listMenuHandler(
    w http.ResponseWriter,
    r *http.Request,
) {
    dishes := app.store.All()

    writeJSON(w, http.StatusOK, dishes)
}

func (app *application) showMenuHandler(
    w http.ResponseWriter,
    r *http.Request,
) {
    id, err := strconv.Atoi(r.PathValue("id"))

    if err != nil {
        writeError(w, http.StatusBadRequest, "Invalid dish ID")
        return
    }

    dish, err := app.store.ByID(id)

    if errors.Is(err, menu.ErrNotFound) {
        writeError(w, http.StatusNotFound, "Dish not found")
        return
    }

    if err != nil {
        writeError(w, http.StatusInternalServerError, "Something went wrong")
        return
    }

    writeJSON(w, http.StatusOK, dish)
}

type createOrderRequest struct {
    Items []struct {
        DishID   int `json:"dish_id"`
        Quantity int `json:"quantity"`
    } `json:"items"`

    DeliveryArea string `json:"delivery_area"`
}

func (app *application) createOrderHandler(
    w http.ResponseWriter,
    r *http.Request,
) {
    var input createOrderRequest

    decoder := json.NewDecoder(
        http.MaxBytesReader(w, r.Body, 1<<20),
    )

    decoder.DisallowUnknownFields()

    err := decoder.Decode(&input)

    if err != nil {
        writeError(w, http.StatusBadRequest, "Invalid JSON body")
        return
    }

    var extra any

    err = decoder.Decode(&extra)

    if err != io.EOF {
        writeError(w, http.StatusBadRequest, "Request must contain one JSON object")
        return
    }
//validation
    if len(input.Items) == 0 {
        writeError(w, http.StatusBadRequest, "Order must contain at least one item")
        return
    }

    var subtotal int

    orderItems := make([]order.Item, 0, len(input.Items))
//price calculation
    for _, requestedItem := range input.Items {
        if requestedItem.Quantity <= 0 {
            writeError(w, http.StatusBadRequest, "Quantity must be greater than zero")
            return
        }

        dish, err := app.store.ByID(requestedItem.DishID)

        if err != nil {
            writeError(w, http.StatusBadRequest, "Invalid dish ID")
            return
        }

        lineTotal := dish.PriceSantim * requestedItem.Quantity
        subtotal += lineTotal

        orderItems = append(orderItems, order.Item{
            DishID:      dish.ID,
            Quantity:    requestedItem.Quantity,
            PriceSantim: dish.PriceSantim,
        })
    }

    service := subtotal * 5 / 100

    deliveryFee := 0

    if subtotal < 50000 {
        deliveryFee, err = delivery.Fee(input.DeliveryArea)

        if err != nil {
            writeError(w, http.StatusBadRequest, "Invalid delivery area")
            return
        }
    }

    newOrder := order.Order{
        Items:          orderItems,
        DeliveryArea:   input.DeliveryArea,
        SubtotalSantim: subtotal,
        ServiceSantim:  service,
        DeliverySantim: deliveryFee,
        TotalSantim:    subtotal + service + deliveryFee,
    }
//saving the order
    createdOrder, err := app.orders.Create(newOrder)

    if err != nil {
        writeError(w, http.StatusInternalServerError, "Could not create order")
        return
    }

    w.Header().Set(
        "Location",
        "/orders/"+createdOrder.ID,
    )

    writeJSON(w, http.StatusCreated, createdOrder)
}

func (app *application) showOrderHandler(
    w http.ResponseWriter,
    r *http.Request,
) {
    id := r.PathValue("id")

    existingOrder, err := app.orders.ByID(id)

    if errors.Is(err, order.ErrNotFound) {
        writeError(w, http.StatusNotFound, "Order not found")
        return
    }

    if err != nil {
        writeError(w, http.StatusInternalServerError, "Something went wrong")
        return
    }

    writeJSON(w, http.StatusOK, existingOrder)
}