package ports

import "testing"

func TestParseProcNet(t *testing.T) {
	data := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:0050 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 111 1 0 100 0 0 10 0
   1: 0100007F:0051 0100007F:C350 01 00000000:00000000 00:00000000 00000000     0        0 222 1 0 100 0 0 10 0
`
	got := parseProcNet("tcp", data)
	if len(got) != 1 || got[0].addr != "127.0.0.1" || got[0].port != 80 || got[0].inode != "111" {
		t.Fatalf("unexpected: %+v", got)
	}

	ip, port, ok := parseHexAddr("00000000000000000000000001000000:01BB")
	if !ok || ip != "::1" || port != 443 {
		t.Fatalf("ipv6: %s %d %v", ip, port, ok)
	}
}
