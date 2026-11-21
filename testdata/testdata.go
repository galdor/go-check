package testdata

import "uuid"

func RandomName(prefix, suffix string) string {
	var name string

	if prefix != "" {
		name += prefix + "-"
	}

	name += uuid.NewV7().String()

	if suffix != "" {
		name += "-" + suffix
	}

	return name
}

func RandomEmailAddress(prefix string) string {
	address := uuid.NewV7().String()

	if prefix != "" {
		address = prefix + "+" + address
	}

	address += "@example.com"

	return address
}
