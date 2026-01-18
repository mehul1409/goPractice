package main

import (
	"fmt"
	"greetings"
)

func main() {
	message, err := greetings.Hello("")
	if err == nil {
		fmt.Println(message)
	} else {
		fmt.Println(err)
	}
}
