// Package h1reliedlib exports a homemade sentinel used by h1reliedp during init.
package h1reliedlib

import "errors"

var ErrSample = errors.New("sample")

type customErr struct{}

func (customErr) Error() string { return "custom" }

var ErrCustom error = customErr{}
