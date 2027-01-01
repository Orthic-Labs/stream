// The sidecar with the limits the Stream app chooses (stream/crates/stream-server/src/main.rs).
package main

import (
	"os"
	"time"

	streamserver "github.com/bogusyogi/rightkit/stream-server/go"
)

// Set at build time with -ldflags "-X main.version=...".
var version = "0.0.0"

func main() {
	os.Exit(streamserver.Main(version, streamserver.Limits{
		KeepFreeBytes:  2 << 30,
		MaxConnections: 16,
		MaxHeadBytes:   16 * 1024,
		HeadTimeout:    10 * time.Second,
		MaxTrackers:    64,
		OpenTimeout:    180 * time.Second,
	}))
}
