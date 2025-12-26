package main

import (
	"flag"
	"log"
	"os"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/api"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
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

	// Load and validate configuration
	cfg, err := api.LoadConfig(*port, *keystorePath, *keystorePassword, *encryptKeys)
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	// Initialize logger with configuration
	core.SetLogLevel(cfg.LogLevel)
	core.SetStructuredLogging(cfg.StructuredLogging)

	core.Info("Starting server", map[string]interface{}{
		"port":             cfg.Port,
		"log_level":        cfg.LogLevel,
		"structured_logging": cfg.StructuredLogging,
		"cors_origin":      cfg.CORSOrigin,
		"api_key_set":      cfg.APIKey != "",
		"rate_limit_rps":   cfg.RateLimitRPS,
		"max_body_bytes":   cfg.MaxBodyBytes,
	})

	server, err := api.NewServer(cfg.Port, cfg.KeystorePath, cfg.KeystorePassword, cfg.EncryptKeys)
	if err != nil {
		core.Error("Failed to create server", map[string]interface{}{
			"error": err.Error(),
		})
		log.Fatalf("Failed to create server: %v", err)
	}

	if err := server.Start(); err != nil {
		core.Error("Server error", map[string]interface{}{
			"error": err.Error(),
		})
		log.Fatalf("Server error: %v", err)
	}
}
