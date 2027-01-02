package collector

import (
	"net/netip"
	"strings"
	"testing"
)

func TestParseHexAddress(t *testing.T) {
	cases := map[string]string{
		"0100007F:1F90":                         "127.0.0.1:8080",
		"00000000:0016":                         "0.0.0.0:22",
		"00000000000000000000000001000000:0050": "[::1]:80",
		"0000000000000000FFFF00000A4CA8C0:0016": "192.168.76.10:22",
	}

	for input, expected := range cases {
		address, err := parseHexAddress(input)
		if err != nil || address.String() != expected {
			t.Errorf("%s: got %s (%v), want %s", input, address, err, expected)
		}
	}
}

func TestBuildSnapshot(t *testing.T) {
	sample := `  sl  local_address rem_address   st
   0: 00000000:0016 00000000:0000 0A 00000000:00000000 00:00000000 00000000 1000
   1: 324CA8C0:0016 0A4CA8C0:C350 01 00000000:00000000 00:00000000 00000000 0
   2: 324CA8C0:D431 08080808:01BB 01 00000000:00000000 00:00000000 00000000 0
   3: 0100007F:1F90 0100007F:C351 01 00000000:00000000 00:00000000 00000000 0`

	sockets, err := parseTCPSockets(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}

	snapshot := buildSnapshot(sockets)

	if len(snapshot.ListeningPorts) != 1 || snapshot.ListeningPorts[0].Address.Port() != 22 || snapshot.ListeningPorts[0].UserID != 1000 {
		t.Fatalf("unexpected ports: %v", snapshot.ListeningPorts)
	}
	if len(snapshot.Connections) != 2 {
		t.Fatalf("unexpected connections: %+v", snapshot.Connections)
	}

	incoming := snapshot.Connections[0]
	if !incoming.IsIncoming || incoming.RemoteAddress != netip.MustParseAddr("192.168.76.10") {
		t.Errorf("unexpected incoming: %+v", incoming)
	}
	if snapshot.Connections[1].IsIncoming {
		t.Errorf("expected outgoing: %+v", snapshot.Connections[1])
	}
}