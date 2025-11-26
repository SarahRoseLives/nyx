package ssh

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"

	"nyx/config"

	"github.com/creack/pty"
	"github.com/gliderlabs/ssh"
	"golang.org/x/crypto/bcrypt"
)

func Start(l net.Listener, cfg *config.Config) {
	// Ensure Host Key Exists
	keyPath := ensureHostKey()

	server := &ssh.Server{
		HostSigners: []ssh.Signer{}, // Will load from file via option
		Handler: func(s ssh.Session) {
			handleSession(s, cfg)
		},
		PublicKeyHandler: func(ctx ssh.Context, key ssh.PublicKey) bool {
			// Check against all users
			for _, u := range cfg.Users {
				for _, authKey := range u.AuthorizedKeys {
					parsed, _, _, _, err := ssh.ParseAuthorizedKey([]byte(authKey))
					if err == nil && ssh.KeysEqual(key, parsed) {
						return true
					}
				}
			}
			return false
		},
		PasswordHandler: func(ctx ssh.Context, password string) bool {
			// Check against all users
			for _, u := range cfg.Users {
				if u.Username == ctx.User() {
					err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
					if err == nil {
						return true
					}
				}
			}
			return false
		},
	}

	// Load Host Key
	if err := server.SetOption(ssh.HostKeyFile(keyPath)); err != nil {
		log.Printf("Warning: Could not load host key: %v", err)
	}

	log.Println("👻 Nyx SSH Interface Listening...")
	server.Serve(l)
}

func handleSession(s ssh.Session, cfg *config.Config) {
	io.WriteString(s, fmt.Sprintf("%s\n\n", cfg.WelcomeMessage))

	// Allocate PTY
	ptyReq, winCh, isPty := s.Pty()
	if !isPty {
		io.WriteString(s, "Non-interactive commands not supported.\n")
		s.Exit(1)
		return
	}

	cmd := exec.Command("bash") // Or "sh" or "zsh"
	cmd.Env = append(os.Environ(), fmt.Sprintf("TERM=%s", ptyReq.Term))

	// Start PTY
	f, err := pty.Start(cmd)
	if err != nil {
		io.WriteString(s, "Failed to start shell.\n")
		return
	}
	defer f.Close()

	// Handle Window Resizing
	go func() {
		for win := range winCh {
			setWinsize(f, win.Width, win.Height)
		}
	}()

	// Pipe I/O
	go func() { io.Copy(f, s) }() // Input from SSH to PTY
	io.Copy(s, f)                 // Output from PTY to SSH

	cmd.Wait()
}

// Generate RSA Host Key if missing
func ensureHostKey() string {
	cwd, _ := os.Getwd()
	path := filepath.Join(cwd, "data", "host_key")
	os.MkdirAll(filepath.Dir(path), 0700)

	if _, err := os.Stat(path); err == nil {
		return path
	}

	fmt.Println("🔑 Generating persistent Host Key...")
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	keyBytes := x509.MarshalPKCS1PrivateKey(key)
	block := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: keyBytes}
	os.WriteFile(path, pem.EncodeToMemory(block), 0600)
	return path
}

// Helper for window resizing
func setWinsize(f *os.File, w, h int) {
	pty.Setsize(f, &pty.Winsize{
		Rows: uint16(h),
		Cols: uint16(w),
		X:    0,
		Y:    0,
	})
}