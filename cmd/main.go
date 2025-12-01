package main

import (
	"fmt"
	"time"
)

func channelPing(c1 chan string) {
	for {
		time.Sleep(1 * time.Second)
		c1 <- "Ping"
	}

}

func channelPong(c2 chan string) {
	for {
		time.Sleep(1 * time.Second)
		c2 <- "Pong"
	}
}

func main() {
	c1 := make(chan string, 1)
	c2 := make(chan string, 1)
	pingTurn := true

	go channelPing(c1)
	go channelPong(c2)

	for {
		select {
		case msg := <-c1:
			if pingTurn {
				fmt.Println(msg)
				pingTurn = false
			}
		case msg := <-c2:
			if !pingTurn {
				fmt.Println(msg)
				pingTurn = true
			}
		}
	}
}
