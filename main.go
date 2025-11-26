package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"nyx/config"
	"nyx/ssh"
	"nyx/tor"

	"golang.org/x/crypto/bcrypt"
	gossh "golang.org/x/crypto/ssh"
)

func main() {
	genPass := flag.String("gen-pass", "", "Generate a bcrypt hash for a password and exit")
	genKey := flag.Bool("gen-key", false, "Generate a new Ed25519 SSH keypair and exit")
	flag.Parse()

	if *genPass != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*genPass), bcrypt.DefaultCost)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\nPass: %s\nHash: %s\n\nCopy hash to config.yaml\n", *genPass, string(hash))
		return
	}

	if *genKey {
		pub, priv, _ := ed25519.GenerateKey(rand.Reader)
		privBlock, _ := gossh.MarshalPrivateKey(priv, "")
		pemData := pem.EncodeToMemory(privBlock)
		sshPub, _ := gossh.NewPublicKey(pub)
		pubBytes := gossh.MarshalAuthorizedKey(sshPub)

		fmt.Println("\n🔑 NEW CLIENT IDENTITY GENERATED")
		fmt.Println(string(pemData))
		fmt.Println("Public Key (for config.yaml):")
		fmt.Println(string(pubBytes))
		return
	}

	// Load Config
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("❌ Startup Error: %v\n", err)
		fmt.Println("Usage: ./nyx -gen-pass <password>")
		os.Exit(1)
	}

	// Start Tor (Pass the persistence flag)
	t, listener := tor.Start(cfg.PersistentIdentity)
	defer t.Close()
	defer listener.Close()

	// Start SSH
	go ssh.Start(listener, cfg)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n🌑 Shutting down Nyx...")
}