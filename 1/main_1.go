package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
)

type Values struct {
	IntDecimal int
	IntOctal   int
	IntHex     int
	Float      float64
	Str        string
	Bool       bool
	Complex    complex64
}

func typesOf(v Values) []string {
	return []string{
		reflect.TypeOf(v.IntDecimal).String(),
		reflect.TypeOf(v.IntOctal).String(),
		reflect.TypeOf(v.IntHex).String(),
		reflect.TypeOf(v.Float).String(),
		reflect.TypeOf(v.Str).String(),
		reflect.TypeOf(v.Bool).String(),
		reflect.TypeOf(v.Complex).String(),
	}
}

func toString(v Values) string {
	return fmt.Sprintf(
		"%d %o %x %f %s %t %v",
		v.IntDecimal,
		v.IntOctal,
		v.IntHex,
		v.Float,
		v.Str,
		v.Bool,
		v.Complex,
	)
}

func toRuneSlice(s string) []rune {
	return []rune(s)
}

func addSalt(runes []rune, salt string) []rune {
	mid := len(runes) / 2
	saltRunes := []rune(salt)
	res := make([]rune, 0, len(runes)+len(saltRunes))
	res = append(res, runes[:mid]...)
	res = append(res, saltRunes...)
	res = append(res, runes[mid:]...)
	return res
}

func hashSHA256(runes []rune) string {
	b := []byte(string(runes))
	sum := sha256.Sum256(b)
	return fmt.Sprintf("%x", sum)
}

func main() {
	values := Values{
		IntDecimal: 42,
		IntOctal:   052,
		IntHex:     0x2A,
		Float:      3.14,
		Str:        "Golang",
		Bool:       true,
		Complex:    1 + 2i,
	}

	fmt.Println("Типы:", typesOf(values))

	joined := toString(values)
	fmt.Println("Объединённая строка:", joined)

	runes := toRuneSlice(joined)
	runesWithSalt := addSalt(runes, "go-2024")

	hash := hashSHA256(runesWithSalt)
	fmt.Println("SHA256:", hash)
}
