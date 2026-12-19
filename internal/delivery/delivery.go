package delivery

import "errors"

var ErrInvalidArea = errors.New("invalid delivery area")

func Fee(area string) (int, error) {
    switch area {
    case "Bole":
        return 5000, nil

    case "Piassa":
        return 7000, nil

    case "CMC":
        return 6000, nil

    case "Kazanchis":
        return 4000, nil

    case "Gerji":
        return 5000, nil

    default:
        return 0, ErrInvalidArea
    }
}