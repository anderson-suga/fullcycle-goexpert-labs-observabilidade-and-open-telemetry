package entity

import (
	"errors"
	"regexp"
)

type Zipcode struct {
    Value string
}

func NewZipcode(value string) (*Zipcode, error) {
    // simple validation: must be 8 digits
    if !regexp.MustCompile(`^\d{8}$`).MatchString(value) {
        return nil, errors.New("invalid zipcode")
    }

    return &Zipcode{Value: value}, nil
}