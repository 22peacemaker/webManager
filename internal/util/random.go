package util

import "math/rand"

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func GenRandomString(n int) string {
	b := make([]byte, n)
	for i := range n {
		b[i] = letters[rand.Int63()%int64(len(letters))]
	}

	return string(b)
}
