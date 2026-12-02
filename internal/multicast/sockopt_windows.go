//go:build windows

package multicast

import (
	"net"
	"syscall"
)

func setReuseAddr(fd uintptr) error {
	return syscall.SetsockoptInt(syscall.Handle(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
}

func joinGroup(fd uintptr, group net.IP) error {
	return syscall.SetsockoptIPMreq(syscall.Handle(fd), syscall.IPPROTO_IP, syscall.IP_ADD_MEMBERSHIP, membership(group))
}

func leaveGroup(fd uintptr, group net.IP) error {
	return syscall.SetsockoptIPMreq(syscall.Handle(fd), syscall.IPPROTO_IP, syscall.IP_DROP_MEMBERSHIP, membership(group))
}

func setMulticastTTL(fd uintptr, ttl int) error {
	return syscall.SetsockoptInt(syscall.Handle(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_TTL, ttl)
}

func getMulticastTTL(fd uintptr) (int, error) {
	return syscall.GetsockoptInt(syscall.Handle(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_TTL)
}

func setMulticastLoop(fd uintptr, enabled bool) error {
	return syscall.SetsockoptInt(syscall.Handle(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_LOOP, boolValue(enabled))
}

func getMulticastLoop(fd uintptr) (int, error) {
	return syscall.GetsockoptInt(syscall.Handle(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_LOOP)
}

func membership(group net.IP) *syscall.IPMreq {
	var request syscall.IPMreq
	copy(request.Multiaddr[:], group.To4())

	return &request
}
