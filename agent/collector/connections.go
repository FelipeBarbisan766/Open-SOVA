package collector

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/netip"
	"os"
	"sort"
	"strconv"
	"strings"
)

const (
	tcpStatsPath  = "/proc/net/tcp"
	tcp6StatsPath = "/proc/net/tcp6"

	stateEstablished = "01"
	stateListen      = "0A"

	localAddressColumn  = 1
	remoteAddressColumn = 2
	stateColumn         = 3
	userIDColumn        = 7
	minimumTCPColumns   = 8

	hexWordLength = 8
)

// tcpSocket is one line of /proc/net/tcp, already decoded.
type tcpSocket struct {
	local  netip.AddrPort
	remote netip.AddrPort
	state  string
	userID uint32
}

// Connection is an established connection with another machine.
type Connection struct {
	LocalPort     uint16
	RemoteAddress netip.Addr
	IsIncoming    bool
}

// ListeningPort carries the owner user, which the kernel exposes without root.
type ListeningPort struct {
	Address netip.AddrPort
	UserID  uint32
}

type ConnectionSnapshot struct {
	ListeningPorts []ListeningPort
	Connections    []Connection
}

func CollectConnections() (ConnectionSnapshot, error) {
	var sockets []tcpSocket

	for _, path := range []string{tcpStatsPath, tcp6StatsPath} {
		fileSockets, err := readTCPFile(path)
		if err != nil {
			return ConnectionSnapshot{}, err
		}
		sockets = append(sockets, fileSockets...)
	}

	return buildSnapshot(sockets), nil
}

func readTCPFile(path string) ([]tcpSocket, error) {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil // tcp6 is absent when IPv6 is disabled
	}
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	sockets, err := parseTCPSockets(file)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return sockets, nil
}

func parseTCPSockets(reader io.Reader) ([]tcpSocket, error) {
	var sockets []tcpSocket
	scanner := bufio.NewScanner(reader)
	scanner.Scan() // header line

	for scanner.Scan() {
		columns := strings.Fields(scanner.Text())
		if len(columns) < minimumTCPColumns {
			return nil, fmt.Errorf("unexpected line format: %q", scanner.Text())
		}

		local, err := parseHexAddress(columns[localAddressColumn])
		if err != nil {
			return nil, err
		}

		remote, err := parseHexAddress(columns[remoteAddressColumn])
		if err != nil {
			return nil, err
		}

		userID, err := strconv.ParseUint(columns[userIDColumn], 10, 32)
		if err != nil {
			return nil, fmt.Errorf("invalid user id %q: %w", columns[userIDColumn], err)
		}

		sockets = append(sockets, tcpSocket{
			local:  local,
			remote: remote,
			state:  columns[stateColumn],
			userID: uint32(userID),
		})
	}

	return sockets, scanner.Err()
}

// parseHexAddress decodes values such as "0100007F:1F90" (127.0.0.1:8080).
// The kernel writes each 32-bit word of the IP in little-endian order (x86 and ARM).
func parseHexAddress(value string) (netip.AddrPort, error) {
	hexIP, hexPort, found := strings.Cut(value, ":")
	if !found || len(hexIP)%hexWordLength != 0 {
		return netip.AddrPort{}, fmt.Errorf("invalid address %q", value)
	}

	ipBytes, err := hex.DecodeString(hexIP)
	if err != nil {
		return netip.AddrPort{}, fmt.Errorf("invalid ip %q: %w", hexIP, err)
	}

	for start := 0; start < len(ipBytes); start += 4 {
		word := binary.LittleEndian.Uint32(ipBytes[start:])
		binary.BigEndian.PutUint32(ipBytes[start:], word)
	}

	address, ok := netip.AddrFromSlice(ipBytes)
	if !ok {
		return netip.AddrPort{}, fmt.Errorf("invalid ip length in %q", value)
	}

	port, err := strconv.ParseUint(hexPort, 16, 16)
	if err != nil {
		return netip.AddrPort{}, fmt.Errorf("invalid port %q: %w", hexPort, err)
	}

	// Unmap turns "::ffff:192.168.0.10" back into a plain IPv4 address.
	return netip.AddrPortFrom(address.Unmap(), uint16(port)), nil
}

func buildSnapshot(sockets []tcpSocket) ConnectionSnapshot {
	var snapshot ConnectionSnapshot
	listeningPorts := make(map[uint16]bool)

	// Listening sockets come first: they tell which connections are incoming.
	for _, socket := range sockets {
		if socket.state == stateListen {
			listeningPorts[socket.local.Port()] = true
			snapshot.ListeningPorts = append(snapshot.ListeningPorts, ListeningPort{Address: socket.local, UserID: socket.userID})
		}
	}

	for _, socket := range sockets {
		if socket.state != stateEstablished || socket.remote.Addr().IsLoopback() {
			continue
		}

		snapshot.Connections = append(snapshot.Connections, Connection{
			LocalPort:     socket.local.Port(),
			RemoteAddress: socket.remote.Addr(),
			IsIncoming:    listeningPorts[socket.local.Port()],
		})
	}

	// A stable order lets the caller detect real changes.
	sort.Slice(snapshot.ListeningPorts, func(i, j int) bool {
		first, second := snapshot.ListeningPorts[i].Address, snapshot.ListeningPorts[j].Address
		if first.Port() != second.Port() {
			return first.Port() < second.Port()
		}
		return first.Addr().Less(second.Addr())
	})

	return snapshot
}