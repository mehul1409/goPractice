package main

import (
	"fmt"
	"time"
)

func channel1(ch chan int) {
	time.Sleep(2 * time.Second)
	ch <- 1
}

func channel2(ch chan int) {
	time.Sleep(4 * time.Second)
	ch <- 2
}

func main() {

	ch1 := make(chan int)
	ch2 := make(chan int)

	go channel1(ch1)
	go channel2(ch2)

	select {
	case msg1 := <-ch1:
		fmt.Println(msg1)
	case msg2 := <-ch2:
		fmt.Println(msg2)
	}

}
