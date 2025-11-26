package tor

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/cretz/bine/tor"
)

// Start launches Tor.
// if persistent is true, it stores keys in ./data/tor (Address stays same).
// if persistent is false, it uses a temp dir (Address changes every run).
func Start(persistent bool) (*tor.Tor, net.Listener) {
	fmt.Println("🧅 Initializing Tor...")

	var dataDir string
	var err error

	if persistent {
		cwd, _ := os.Getwd()
		dataDir = filepath.Join(cwd, "data", "tor")
		os.MkdirAll(dataDir, 0700)
		fmt.Println("💾 Mode: PERSISTENT Identity (Keys saved to data/tor)")
	} else {
		// Create a temp directory for this run only
		dataDir, err = os.MkdirTemp("", "nyx-tor-")
		if err != nil {
			log.Fatalf("Failed to create temp dir: %v", err)
		}
		fmt.Println("👻 Mode: EPHEMERAL Identity (New address every run)")
	}

	// Start Tor Daemon
	t, err := tor.Start(nil, &tor.StartConf{
		DataDir: dataDir,
		// NoAutoSocksPort: true, // Optional: Disable SOCKS if we only want hidden service
	})
	if err != nil {
		log.Fatalf("Fatal Tor Error: %v", err)
	}

	// Create Onion Service
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	fmt.Println("🔮 Publishing Onion Service...")
	onion, err := t.Listen(ctx, &tor.ListenConf{
		Version3:    true,
		RemotePorts: []int{22},
	})
	if err != nil {
		log.Fatalf("Failed to create listener: %v", err)
	}

	fmt.Printf("\n✨ NYX LIVE AT: %s.onion\n\n", onion.ID)

	// If ephemeral, we should register a cleanup to delete the temp dir on exit.
	// However, bine cleans up the process. The temp folder might remain on disk
	// unless we explicitly defer removal in main, but for now, this is sufficient logic.

	return t, onion
}