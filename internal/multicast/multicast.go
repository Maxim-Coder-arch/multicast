package multicast

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"syscall"
	"time"
)

const (
	DefaultGroup = "239.1.1.1"
	DefaultPort  = 5007
)

type Listener struct {
	conn  *net.UDPConn
	group net.IP
}

func Listen(group string, port int) (*Listener, error) {
	ip := net.ParseIP(group).To4()
	if ip == nil {
		return nil, fmt.Errorf("invalid IPv4 multicast group %q", group)
	}

	config := net.ListenConfig{
		Control: func(_, _ string, raw syscall.RawConn) error {
			var controlErr error

			if err := raw.Control(func(fd uintptr) {
				controlErr = setReuseAddr(fd)
			}); err != nil {
				return err
			}

			return controlErr
		},
	}

	packetConn, err := config.ListenPacket(context.Background(), "udp4", ":"+strconv.Itoa(port))
	if err != nil {
		return nil, err
	}

	conn, ok := packetConn.(*net.UDPConn)
	if !ok {
		packetConn.Close()
		return nil, fmt.Errorf("unexpected connection type %T", packetConn)
	}

	return &Listener{conn: conn, group: ip}, nil
}

func (l *Listener) Join() error {
	return l.withFD(func(fd uintptr) error {
		return joinGroup(fd, l.group)
	})
}

func (l *Listener) Leave() error {
	return l.withFD(func(fd uintptr) error {
		return leaveGroup(fd, l.group)
	})
}

func (l *Listener) Read(buffer []byte) (int, *net.UDPAddr, error) {
	return l.conn.ReadFromUDP(buffer)
}

func (l *Listener) SetReadDeadline(deadline time.Time) error {
	return l.conn.SetReadDeadline(deadline)
}

func (l *Listener) Close() error {
	return l.conn.Close()
}

func (l *Listener) withFD(action func(fd uintptr) error) error {
	raw, err := l.conn.SyscallConn()
	if err != nil {
		return err
	}

	var actionErr error

	if err := raw.Control(func(fd uintptr) {
		actionErr = action(fd)
	}); err != nil {
		return err
	}

	return actionErr
}

type Sender struct {
	conn *net.UDPConn
}

func Dial(group string, port int) (*Sender, error) {
	address, err := net.ResolveUDPAddr("udp4", net.JoinHostPort(group, strconv.Itoa(port)))
	if err != nil {
		return nil, err
	}

	if address.IP.To4() == nil {
		return nil, fmt.Errorf("invalid IPv4 multicast group %q", group)
	}

	conn, err := net.DialUDP("udp4", nil, address)
	if err != nil {
		return nil, err
	}

	return &Sender{conn: conn}, nil
}

func (s *Sender) Send(payload []byte) error {
	_, err := s.conn.Write(payload)
	return err
}

func (s *Sender) SetTTL(ttl int) error {
	if ttl < 0 || ttl > 255 {
		return fmt.Errorf("ttl out of range: %d", ttl)
	}

	return s.withFD(func(fd uintptr) error {
		return setMulticastTTL(fd, ttl)
	})
}

func (s *Sender) TTL() (int, error) {
	var ttl int

	err := s.withFD(func(fd uintptr) error {
		value, err := getMulticastTTL(fd)
		ttl = value
		return err
	})

	return ttl, err
}

func (s *Sender) SetLoopback(enabled bool) error {
	return s.withFD(func(fd uintptr) error {
		return setMulticastLoop(fd, enabled)
	})
}

func (s *Sender) Loopback() (int, error) {
	var loopback int

	err := s.withFD(func(fd uintptr) error {
		value, err := getMulticastLoop(fd)
		loopback = value
		return err
	})

	return loopback, err
}

func (s *Sender) Close() error {
	return s.conn.Close()
}

func (s *Sender) withFD(action func(fd uintptr) error) error {
	raw, err := s.conn.SyscallConn()
	if err != nil {
		return err
	}

	var actionErr error

	if err := raw.Control(func(fd uintptr) {
		actionErr = action(fd)
	}); err != nil {
		return err
	}

	return actionErr
}

func boolValue(value bool) int {
	if value {
		return 1
	}

	return 0
}
