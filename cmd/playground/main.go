package main

import (
	"crypto/rand"
	"fmt"
)

func generateRecoveryCode() string {
	return rand.Text()[:4] + "-" + rand.Text()[:4]
}

func generateAllCodes() []string {
	out := make([]string, 4)

	for i := range 4 {
		out[i] = generateRecoveryCode()
	}

	return out
}

func main() {
	fmt.Println(generateAllCodes())
}
