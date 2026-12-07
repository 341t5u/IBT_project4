package delivery

import "errors"

var ErrUnservedArea = errors.New("delivery area is not served")

var deliveryFees = map[string]int{
    "Bole":       5000,
    "Piassa":     7000,
    "CMC":        6000,
    "Kazanchis":  4000,
    "Gerji":      5000,
}

func FeeSantim(area string) (int, error) {
    fee, ok := deliveryFees[area]

    if !ok {
        return 0, ErrUnservedArea
    }

    return fee, nil
}