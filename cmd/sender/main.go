package main

import (
	"fmt"
	"os"
	"time"

	"multicast/internal/multicast"
)

const (
	messageCount = 30
	sendInterval = time.Second
)

func main() {
	sender, err := multicast.Dial(multicast.DefaultGroup, multicast.DefaultPort)
	if err != nil {
		exitf("не удалось открыть сокет: %v", err)
	}
	defer sender.Close()

	if err := sender.SetTTL(1); err != nil {
		exitf("не удалось установить TTL: %v", err)
	}

	for i := 1; i <= messageCount; i++ {
		message := fmt.Sprintf("Групповое сообщение №%d", i)

		if err := sender.Send([]byte(message)); err != nil {
			exitf("ошибка отправки: %v", err)
		}

		fmt.Println("Отправлено:", message)
		time.Sleep(sendInterval)
	}
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
