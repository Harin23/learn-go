// Package price works out what a visitor pays to get in. This code is correct:
// don't change it. Your job is to write its tests, in price_test.go.
package price

import "errors"

// ErrBadAge means the age can't be real.
var ErrBadAge = errors.New("age can't be negative")

// Price returns the entry price in cents.
//
//	under 5      free, every day
//	5 to 12       500
//	13 to 64     1000
//	65 and over   700
//
// Weekends cost 200 more, except for visitors who get in free. A negative age
// returns 0 and ErrBadAge.
func Price(age int, weekend bool) (int, error) {
	if age < 0 {
		return 0, ErrBadAge
	}

	var cents int
	switch {
	case age < 5:
		return 0, nil
	case age <= 12:
		cents = 500
	case age <= 64:
		cents = 1000
	default:
		cents = 700
	}
	if weekend {
		cents += 200
	}
	return cents, nil
}
