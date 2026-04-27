package main

import (
	"sync/atomic"
)

const base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

var counter int64 = 0

func encodeBase62(num int64) string {
	if num == 0 {
		return "0"
	}

	result := []byte{}
	for num > 0 {
		result = append([]byte{base62Chars[num%62]}, result...)
		num /= 62
	}
	return string(result)
}

func generateShortCode() string {
	id := atomic.AddInt64(&counter, 1)
	return encodeBase62(id)
}