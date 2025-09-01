package main

import (
	"fmt"
	"net"
	"sort"
)

func workers(ports, results chan int) {
	for p := range ports {
		address := fmt.Sprintf("127.0.0.1:%d", p)
		conn, err := net.Dial("tcp", address)
		if err != nil {
			results <- 0
			continue
		}
		conn.Close()
		results <- p
	}
}

func main() {
	ports := make(chan int, 100)
	results := make(chan int)
	var openPorts []int
	for i := 0; i < cap(ports); i++ {
		go workers(ports, results)
	}
	go func() {
		for i := 1; i < 1025; i++ {
			ports <-i
		}
	}()
	for i := 0; i < 1025; i++ {
		port := <-results
		if port != 0 {
			openPorts = append(openPorts, port)
		}
	}
	close(ports)
	close(results)
	sort.Ints(openPorts)
	for _, port := range openPorts {
		fmt.Printf("Successfully connected to port: %d\n", port)
	}
}