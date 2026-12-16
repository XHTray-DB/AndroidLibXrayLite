// Command tcpspoofing-root-helper opens the two raw sockets needed by the Xray
// TCP-Spoofing transport and transfers them to the app process over a Unix socket.
// It is intended to be invoked by Android's su command and exits after the transfer.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/xtls/xray-core/transport/internet/tcpspoofing"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] == "" {
		fmt.Fprintln(os.Stderr, "usage: tcpspoofing-root-helper <unix-socket-path> <output-bypass-mark>")
		os.Exit(2)
	}
	mark, err := strconv.ParseUint(os.Args[2], 10, 32)
	if err != nil || mark == 0 {
		fmt.Fprintln(os.Stderr, "tcpspoofing-root-helper: output bypass mark must be a nonzero uint32")
		os.Exit(2)
	}
	if err := tcpspoofing.RunRootHelper(os.Args[1], uint32(mark)); err != nil {
		fmt.Fprintln(os.Stderr, "tcpspoofing-root-helper:", err)
		os.Exit(1)
	}
}
