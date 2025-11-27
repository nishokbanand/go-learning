package main

import (
	"fmt"
	// "sync"
	"time"
)

//channel is blocked whenever it sends or recevies and it open after the operation is completed
//can use a buffered channel of somesize to send messages until the buffer is full
//select statement is used to coorodinate between channels so that we dont have to wait for the slow channel to finish to continue

//time.After gives me a channel that responds when the time is up
//ticker := time.NewTicker(time.Second * 2).C gives me a channel that responds for each 2 seconds

//counting semaphore -> a buffered channel -> fills up the max limit and if we need to add another one we have to remove one.
//mutex is just a good implementation of  a counting semaphore
// cs := make(chan bool, 1)
/*for eg := go func() {
mutex.lock() // same as cs <- true
n++
mutex.Unlock() // <-cs
*/

func coroutines() {
	// var wg sync.WaitGroup
	// wg.Add(1)
	// go func() {
	// 	count("sheep")
	// 	wg.Done()
	// }()
	// wg.Wait()

	c1 := make(chan string)
	c2 := make(chan string)
	go func() {
		for {
			c1 <- "500 Millseconds"
			time.Sleep(time.Millisecond * 500)
		}

	}()
	go func() {
		for {
			c2 <- "2 Seconds"
			time.Sleep(time.Second * 2)
		}
	}()
	// for {
	// 	fmt.Println(<-c1)
	// 	fmt.Println(<-c2)
	// }
	for {
		select {
		case msg1 := <-c1:
			fmt.Println(msg1)
		case msg2 := <-c2:
			fmt.Println(msg2)
		}
	}
}

// func count(thing string) {
// 	for i := 0; i <= 5; i++ {
// 		fmt.Println(i, thing)
// 		time.Sleep(time.Second * 2)
// 	}
// }
/*
seive(100)
func generator(limit int, ch chan<- int) {
	for i := 2; i < limit; i++ {
		ch <- i
	}
	close(ch)
}

func filter(src <-chan int, dest chan<- int, prime int) {
	for i := range src {
		if i%prime != 0 {
			dest <- i
		}
	}
	close(dest)
}

func seive(limit int) {
	ch := make(chan int)
	go generator(limit, ch)
	for {
		prime, ok := <-ch
		if !ok {
			break
		}
		ch1 := make(chan int)
		go filter(ch, ch1, prime)
		ch = ch1
		fmt.Print(prime, " ")
	}
}
*/
