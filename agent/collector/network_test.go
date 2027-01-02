package collector

import (
	"strings"
	"testing"
	"time"
)

func TestParseNetworkStats(t *testing.T) {
	sample := `Inter-|   Receive                |  Transmit
 face |bytes    packets errs drop fifo frame compressed multicast|bytes packets
    lo: 500 5 0 0 0 0 0 0 500 5 0 0 0 0 0 0
enp3s0: 1000 10 0 0 0 0 0 0 2000 20 0 0 0 0 0 0
veth1a2: 300 3 0 0 0 0 0 0 300 3 0 0 0 0 0 0`

	counters, err := parseNetworkStats(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}

	expected := NetworkCounters{BytesReceived: 1000, BytesSent: 2000}
	if len(counters) != 1 || counters["enp3s0"] != expected {
		t.Fatalf("unexpected counters: %+v", counters)
	}
}

func TestCalculateNetworkRates(t *testing.T) {
	previous := map[string]NetworkCounters{"eth0": {1000, 2000}, "eth1": {900, 900}}
	current := map[string]NetworkCounters{"eth0": {3000, 2500}, "eth1": {10, 10}, "eth2": {50, 50}}

	rates := calculateNetworkRates(previous, current, 2*time.Second)

	expected := NetworkRate{InterfaceName: "eth0", ReceivedBytesPerSecond: 1000, SentBytesPerSecond: 250}
	if len(rates) != 1 || rates[0] != expected {
		t.Fatalf("unexpected rates: %+v", rates)
	}
}
