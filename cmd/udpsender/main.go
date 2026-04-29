package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	address, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		fmt.Println("Error during resolving udp address")
		return
	}

	fmt.Printf("Resolved address: %s\n", address.String())
	connection, err := net.DialUDP("udp", nil, address)

	if err != nil {
		fmt.Println("Error during dial up.")
		return
	}

	defer connection.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(">")
		line, err := reader.ReadString('\n')

		if err != nil {
			fmt.Printf("Error during reading input. Error: %s\n", err.Error())
			return
		}

		_, err = connection.Write([]byte(line))

		if err != nil {
			fmt.Printf("Error during sending line to connection. Error: %s\n", err.Error())
		}
	}
}
