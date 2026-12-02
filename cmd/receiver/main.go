package main

import (
	"fmt"
	"os"

	"multicast/internal/multicast"
)

const bufferSize = 1024

func main() {
	listener, err := multicast.Listen(multicast.DefaultGroup, multicast.DefaultPort)
	if err != nil {
		exitf("не удалось открыть сокет: %v", err)
	}
	defer listener.Close()

	if err := listener.Join(); err != nil {
		exitf("не удалось вступить в группу: %v", err)
	}

	fmt.Printf("Приёмник вступил в группу %s, порт %d\n", multicast.DefaultGroup, multicast.DefaultPort)

	buffer := make([]byte, bufferSize)

	for {
		size, address, err := listener.Read(buffer)
		if err != nil {
			exitf("ошибка приёма: %v", err)
		}

		fmt.Printf("%s: %s\n", address, string(buffer[:size]))
	}
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
