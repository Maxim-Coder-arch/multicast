package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"multicast/internal/multicast"
)

const (
	bufferSize  = 1024
	beforeLeave = 5
	afterReturn = 3
	leaveWait   = 5 * time.Second
)

func main() {
	listener, err := multicast.Listen(multicast.DefaultGroup, multicast.DefaultPort)
	if err != nil {
		exitf("не удалось открыть сокет: %v", err)
	}
	defer listener.Close()

	if err := listener.Join(); err != nil {
		exitf("не удалось вступить в группу: %v", err)
	}

	fmt.Println("Вступили в группу")

	readMessages(listener, beforeLeave)

	if err := listener.Leave(); err != nil {
		exitf("не удалось выйти из группы: %v", err)
	}

	fmt.Println("Вышли из группы, ждём 5 секунд...")

	if err := listener.SetReadDeadline(time.Now().Add(leaveWait)); err != nil {
		exitf("не удалось установить тайм-аут: %v", err)
	}

	message, address, err := readOne(listener)

	switch {
	case err == nil:
		fmt.Printf("Получено после выхода от %s: %s\n", address, message)
	case errors.Is(err, os.ErrDeadlineExceeded):
		fmt.Println("После выхода данные не приходят")
	default:
		exitf("ошибка приёма: %v", err)
	}

	if err := listener.SetReadDeadline(time.Time{}); err != nil {
		exitf("не удалось снять тайм-аут: %v", err)
	}

	if err := listener.Join(); err != nil {
		exitf("не удалось снова вступить в группу: %v", err)
	}

	fmt.Println("Снова вступили в группу")

	readMessages(listener, afterReturn)
}

func readMessages(listener *multicast.Listener, count int) {
	buffer := make([]byte, bufferSize)

	for i := 0; i < count; i++ {
		size, address, err := listener.Read(buffer)
		if err != nil {
			exitf("ошибка приёма: %v", err)
		}

		fmt.Printf("Получено от %s: %s\n", address, string(buffer[:size]))
	}
}

func readOne(listener *multicast.Listener) (string, string, error) {
	buffer := make([]byte, bufferSize)

	size, address, err := listener.Read(buffer)
	if err != nil {
		return "", "", err
	}

	return string(buffer[:size]), address.String(), nil
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
