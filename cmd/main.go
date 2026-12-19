package main

import "fmt"

func main() {

dishes := []struct {
	name string
	price int
}{
	{"Doro Wat", 18500},
	{"Shiro", 12000},
	{"Tibs", 24000},
	{"Kitfo", 20000},
}

subTotal := 0
    for _, dish := range dishes {
	    subTotal += dish.price
    }
serviceFee := int(float64(subTotal) * 0.05)
deliveryArea := "Bole"
deliveryFee := 0
switch deliveryArea {
    case "Bole":
	    deliveryFee = 3000
	case "Kazanchis":
		deliveryFee = 3500
	case "Piassa":
		deliveryFee = 4000
	case "Megenagna":
		deliveryFee = 4500
	default:
		deliveryFee = 5000

}
if subTotal >= 50000 {
	deliveryFee = 0
}
grandTotal := subTotal + serviceFee + deliveryFee
fmt.Printf("Subtotal: ETB %.2f\n", float64(subTotal)/100)
fmt.Printf("Service fee: ETB %.2f\n", float64(serviceFee)/100)
fmt.Printf("Delivery fee: ETB %.2f\n", float64(deliveryFee)/100)
fmt.Printf("Grand total: ETB %.2f\n", float64(grandTotal)/100)

phone := "0911223344"
    if len(phone) >= 2 && phone[:2] == "09" {
		fmt.Println("Customer Phone:", phone)
	}
}











