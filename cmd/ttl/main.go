package main

import (
	"fmt"
	"os"
	"strconv"

	"multicast/internal/multicast"
)

func main() {
	if len(os.Args) != 2 {
		exitf("использование: %s <ttl>", os.Args[0])
	}

	ttl, err := strconv.Atoi(os.Args[1])
	if err != nil || ttl < 0 || ttl > 255 {
		exitf("TTL должен быть целым числом от 0 до 255")
	}

	sender, err := multicast.Dial(multicast.DefaultGroup, multicast.DefaultPort)
	if err != nil {
		exitf("не удалось открыть сокет: %v", err)
	}
	defer sender.Close()

	defaultTTL, err := sender.TTL()
	if err != nil {
		exitf("не удалось прочитать TTL: %v", err)
	}

	defaultLoopback, err := sender.Loopback()
	if err != nil {
		exitf("не удалось прочитать LOOP: %v", err)
	}

	fmt.Printf("TTL по умолчанию: %d\n", defaultTTL)
	fmt.Printf("LOOP по умолчанию: %d\n", defaultLoopback)

	if err := sender.SetTTL(ttl); err != nil {
		exitf("не удалось установить TTL: %v", err)
	}

	actualTTL, err := sender.TTL()
	if err != nil {
		exitf("не удалось прочитать TTL: %v", err)
	}

	fmt.Printf("Установлен TTL: %d (прочитано: %d)\n", ttl, actualTTL)

	if err := sender.Send([]byte(fmt.Sprintf("сообщение с TTL=%d", ttl))); err != nil {
		exitf("ошибка отправки: %v", err)
	}

	fmt.Println("Отправлено с TTL", ttl)

	if err := sender.SetLoopback(false); err != nil {
		exitf("не удалось отключить LOOP: %v", err)
	}

	actualLoopback, err := sender.Loopback()
	if err != nil {
		exitf("не удалось прочитать LOOP: %v", err)
	}

	fmt.Printf("LOOP после отключения: %d\n", actualLoopback)

	if err := sender.Send([]byte("LOOP отключён")); err != nil {
		exitf("ошибка отправки: %v", err)
	}

	fmt.Println("Отправлено: LOOP отключён")
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
