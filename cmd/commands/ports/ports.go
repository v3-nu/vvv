package ports

import (
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/v3-nu/vvv/cmd/utils"
)

var ExportCommands = utils.CommandGroup{
	Command: &cobra.Command{
		Use:     "ports",
		Aliases: []string{"port", "listen"},
		Short:   "List listening ports and the process/user behind them",
		Long:    "List listening ports and the process/user behind them. Run as root to see processes owned by other users.",
		Run: func(cmd *cobra.Command, args []string) {
			switch runtime.GOOS {
			case "linux":
				if err := listLinux(); err != nil {
					fmt.Println("Error listing ports:", err)
					os.Exit(1)
				}
			case "windows":
				run("netstat", "-ano", "-p", "TCP")
			default:
				run("lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-iUDP")
			}
		},
	},
}

func run(name string, args ...string) {
	c := exec.Command(name, args...)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		fmt.Println("Error listing ports:", err)
		os.Exit(1)
	}
}

type socket struct {
	proto, addr, user, pid, process string
	port                            int
	inode                           string
}

func listLinux() error {
	var socks []socket
	for _, proto := range []string{"tcp", "tcp6", "udp", "udp6"} {
		data, err := os.ReadFile("/proc/net/" + proto)
		if err != nil {
			continue // e.g. ipv6 disabled
		}
		socks = append(socks, parseProcNet(proto, string(data))...)
	}

	procs := inodeToProcess()
	for i := range socks {
		if p, ok := procs[socks[i].inode]; ok {
			socks[i].pid, socks[i].process = p[0], p[1]
		} else {
			socks[i].pid, socks[i].process = "-", "-"
		}
	}

	sort.Slice(socks, func(i, j int) bool {
		if socks[i].port != socks[j].port {
			return socks[i].port < socks[j].port
		}
		return socks[i].proto < socks[j].proto
	})

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PROTO\tADDRESS\tPORT\tUSER\tPID\tPROCESS")
	for _, s := range socks {
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\t%s\n", s.proto, s.addr, s.port, s.user, s.pid, s.process)
	}
	return w.Flush()
}

// parseProcNet parses /proc/net/{tcp,tcp6,udp,udp6}, keeping listening TCP and unconnected UDP sockets.
func parseProcNet(proto, data string) []socket {
	var out []socket
	for _, line := range strings.Split(data, "\n")[1:] {
		f := strings.Fields(line)
		if len(f) < 10 {
			continue
		}
		// tcp: 0A = LISTEN; udp: 07 = unconnected (i.e. bound/listening)
		if (strings.HasPrefix(proto, "tcp") && f[3] != "0A") || (strings.HasPrefix(proto, "udp") && f[3] != "07") {
			continue
		}
		ip, port, ok := parseHexAddr(f[1])
		if !ok {
			continue
		}
		name := f[7]
		if u, err := user.LookupId(f[7]); err == nil {
			name = u.Username
		}
		out = append(out, socket{proto: proto, addr: ip, port: port, user: name, inode: f[9]})
	}
	return out
}

// parseHexAddr decodes "0100007F:0050" (kernel byte order, 32-bit little-endian words) into "127.0.0.1", 80.
func parseHexAddr(s string) (string, int, bool) {
	hexIP, hexPort, found := strings.Cut(s, ":")
	b, err := hex.DecodeString(hexIP)
	port, err2 := strconv.ParseUint(hexPort, 16, 16)
	if !found || err != nil || err2 != nil || (len(b) != 4 && len(b) != 16) {
		return "", 0, false
	}
	for i := 0; i < len(b); i += 4 {
		b[i], b[i+1], b[i+2], b[i+3] = b[i+3], b[i+2], b[i+1], b[i]
	}
	return net.IP(b).String(), int(port), true
}

// inodeToProcess maps socket inodes to {pid, process name}. Only processes we may inspect are included.
func inodeToProcess() map[string][2]string {
	out := map[string][2]string{}
	fds, _ := filepath.Glob("/proc/[0-9]*/fd/*")
	for _, fd := range fds {
		link, err := os.Readlink(fd)
		if err != nil || !strings.HasPrefix(link, "socket:[") {
			continue
		}
		inode := strings.TrimSuffix(strings.TrimPrefix(link, "socket:["), "]")
		if _, ok := out[inode]; ok {
			continue
		}
		pid := strings.Split(fd, "/")[2]
		comm, _ := os.ReadFile("/proc/" + pid + "/comm")
		out[inode] = [2]string{pid, strings.TrimSpace(string(comm))}
	}
	return out
}
