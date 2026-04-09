package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	udbAddress, err := net.ResolveUDPAddr("udp", ":42069")
	if err != nil {
		log.Printf("Error starting connection: %s", err)
		return
	}
	conn, err := net.DialUDP("udp", nil, udbAddress)
	if err != nil {
		log.Printf("error dialing a connection: %s", err)
		return
	}
	defer conn.Close()

	buffer := bufio.NewReader(os.Stdin)
	for {
		line, err := buffer.ReadString('\n')
		if err != nil {
			log.Printf("Error reading strings: %s", err)
			break
		}
		l, err := conn.Write([]byte(line))
		if err != nil {
			log.Printf("Error writing to connection")
			break
		}
		fmt.Print("> ")
		log.Print(l)
	}

}
