package main

import (
	"sync"
)

type Recipient struct {
	Name  string
	Email string
}

func main() {

	// ye unbuffered channel hai butffered banne ke liye size dena padhta hai make func ka dusra paramter
	recipientChannel := make(chan Recipient)

	println("Welcome to email dispatcher")
	go loadRecipient("./users.csv", recipientChannel)

	var wg sync.WaitGroup
	for i := 1; i < 6; i++ {
		wg.Add(1)
		go emailWorker(i, recipientChannel, &wg)
	}

	wg.Wait()
}
