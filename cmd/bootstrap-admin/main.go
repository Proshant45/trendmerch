package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"trendmerch-api/internal/admin"
	"trendmerch-api/internal/config"
	"trendmerch-api/internal/database"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "bootstrap admin:", err)
		os.Exit(1)
	}
}

func run() error {
	name := flag.String("name", "", "administrator's name")
	email := flag.String("email", "", "administrator's email")
	flag.Parse()
	if strings.TrimSpace(*name) == "" || strings.TrimSpace(*email) == "" {
		return fmt.Errorf("-name and -email are required; supply the password on stdin")
	}
	// Read one password from stdin, never from command-line arguments or config
	// vars that would remain on the web dyno. bcrypt accepts at most 72 bytes.
	input, err := io.ReadAll(io.LimitReader(os.Stdin, 74))
	if err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	password := strings.TrimSuffix(strings.TrimSuffix(string(input), "\n"), "\r")
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 bytes")
	}
	if len(password) > 72 {
		return fmt.Errorf("password must be at most 72 bytes")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.New(cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := admin.BootstrapAdmin(ctx, admin.NewRepository(db.DB()), *name, *email, password); err != nil {
		return err
	}
	fmt.Println("Administrator created. Existing accounts were not modified.")
	return nil
}
