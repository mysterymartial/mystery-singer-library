package main

import (
	"flag"
	"log"
	"os"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/api"
)

func main() {
	port := flag.Int("port", 8080, "Server port")
	keystorePath := flag.String("keystore", "/var/lib/signer/keystore", "Keystore path")
	keystorePassword := flag.String("password", "", "Keystore password")
	encryptKeys := flag.Bool("encrypt", true, "Encrypt keys")
	flag.Parse()

	if *keystorePassword == "" {
		*keystorePassword = os.Getenv("KEYSTORE_PASSWORD")
		if *keystorePassword == "" {
			log.Fatal("Keystore password required (--password or KEYSTORE_PASSWORD env var)")
		}
	}

	server, err := api.NewServer(*port, *keystorePath, *keystorePassword, *encryptKeys)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	if err := server.Start(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
