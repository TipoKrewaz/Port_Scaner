package main

import (
	"fmt"
	"net"
	// "sync"
	"time"
)





func main() {
	end_port := 8080
	var ports []int
	for i := 444; i <= end_port; i++{
		address := fmt.Sprintf("127.0.0.1:%d", i)
		scan , err := net.DialTimeout("tcp",address,1 * time.Second)
		if err != nil {
			continue
		}
		ports = append(ports, i)
		scan.Close()
	} 
	fmt.Println("Открытые порты:",ports)
}