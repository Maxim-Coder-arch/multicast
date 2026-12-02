package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"multicast/internal/chat"
	"multicast/internal/multicast"
)

const (
	bufferSize = 1024
	whoWait    = 2 * time.Second
)

func main() {
	if len(os.Args) != 2 || strings.TrimSpace(os.Args[1]) == "" {
		exitf("использование: %s <ник>", os.Args[0])
	}

	if err := run(strings.TrimSpace(os.Args[1])); err != nil {
		exitf("%v", err)
	}
}

func run(nick string) error {
	id := fmt.Sprintf("%s#%04d", nick, rand.Intn(9000)+1000)

	listener, err := multicast.Listen(multicast.DefaultGroup, multicast.DefaultPort)
	if err != nil {
		return fmt.Errorf("не удалось открыть сокет приёма: %w", err)
	}
	defer listener.Close()

	if err := listener.Join(); err != nil {
		return fmt.Errorf("не удалось вступить в группу: %w", err)
	}

	sender, err := multicast.Dial(multicast.DefaultGroup, multicast.DefaultPort)
	if err != nil {
		return fmt.Errorf("не удалось открыть сокет отправки: %w", err)
	}
	defer sender.Close()

	if err := sender.SetTTL(1); err != nil {
		return fmt.Errorf("не удалось установить TTL: %w", err)
	}

	send := func(kind chat.Kind, text string) {
		message := chat.New(kind, id, text)

		if err := sender.Send(message.Encode()); err != nil {
			fmt.Fprintf(os.Stderr, "ошибка отправки: %v\n", err)
		}
	}

	hub := newHub()

	go listen(listener, id, nick, hub, send)

	send(chat.KindJoin, "")
	fmt.Println("Вы в чате. Для выхода введите /quit")

	interact(send, hub)

	send(chat.KindLeave, "")

	if err := listener.Leave(); err != nil {
		return fmt.Errorf("не удалось выйти из группы: %w", err)
	}

	return nil
}

func interact(send func(kind chat.Kind, text string), hub *hub) {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		switch line {
		case "":
			continue
		case "/quit":
			return
		case "/who":
			hub.start()
			send(chat.KindWho, "")
			time.Sleep(whoWait)
			printParticipants(hub.finish())
		default:
			send(chat.KindMessage, line)
		}
	}
}

func listen(listener *multicast.Listener, selfID, nick string, hub *hub, send func(kind chat.Kind, text string)) {
	buffer := make([]byte, bufferSize)

	for {
		size, _, err := listener.Read(buffer)
		if err != nil {
			return
		}

		message, err := chat.Decode(buffer[:size])
		if err != nil {
			continue
		}

		if message.SenderID == selfID {
			continue
		}

		switch message.Kind {
		case chat.KindJoin:
			fmt.Printf("*** %s вошёл в чат\n", message.Nick())
		case chat.KindLeave:
			fmt.Printf("*** %s вышел из чата\n", message.Nick())
		case chat.KindMessage:
			fmt.Printf("%s: %s\n", message.Nick(), message.Text)
		case chat.KindWho:
			send(chat.KindHere, nick)
		case chat.KindHere:
			hub.add(message.Nick())
		}
	}
}

func printParticipants(names []string) {
	if len(names) == 0 {
		fmt.Println("Никто не ответил")
		return
	}

	fmt.Printf("В чате: %s\n", strings.Join(names, ", "))
}

type hub struct {
	mutex  sync.Mutex
	names  map[string]struct{}
	active bool
}

func newHub() *hub {
	return &hub{names: make(map[string]struct{})}
}

func (h *hub) start() {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	h.names = make(map[string]struct{})
	h.active = true
}

func (h *hub) add(nick string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if !h.active {
		return
	}

	h.names[nick] = struct{}{}
}

func (h *hub) finish() []string {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	h.active = false

	names := make([]string, 0, len(h.names))
	for name := range h.names {
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
