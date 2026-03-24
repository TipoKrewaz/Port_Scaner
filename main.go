package main

import (
	"fmt"
	"net"
	"sync"
	"time"
)




func scan_ports(wg *sync.WaitGroup,start_port int, end_port int, res chan<- int ) {
	defer wg.Done()
	for i := start_port; i <= end_port; i++ {
		addr := fmt.Sprintf("127.0.0.1:%d",i)
		conn, err := net.DialTimeout("tcp",addr,300*time.Millisecond)
		if err != nil {
			continue
		}
		res <- i

		conn.Close()
	}
}

func main() {
	resch := make(chan int,100)
	wg := sync.WaitGroup{}
	wg.Add(2)
	go scan_ports(&wg,20, 4000,resch)
	go scan_ports(&wg,4001, 8080,resch)
	go func() {
		wg.Wait()
		close(resch)
	}()
	for r := range resch{
		fmt.Printf("Доступен порт %d!!!!\n", r)
	}
	

}