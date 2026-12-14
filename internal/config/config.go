package config

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

// accountsURL lists the accounts a token can use (Harvest ID API).
var accountsURL = "https://id.getharvest.com/api/v2/accounts"

type Config struct {
	HarvestToken     string
	HarvestAccountID string
}

func Load() (*Config, error) {
	// Try to load .env from current directory or parent directories
	// .env file is optional if env vars are already set
	_ = loadEnvFile()

	token := os.Getenv("HARVEST_TOKEN")
	accountID := os.Getenv("HARVEST_ACCOUNT_ID")

	if token == "" {
		return nil, fmt.Errorf("HARVEST_TOKEN not set. Add it to .env file or set as environment variable")
	}

	if accountID == "" {
		id, err := lookupAccountID(token)
		if err != nil {
			return nil, err
		}
		accountID = id
	}

	return &Config{
		HarvestToken:     token,
		HarvestAccountID: accountID,
	}, nil
}

// lookupAccountID finds the token's Harvest account when it has exactly one.
func lookupAccountID(token string) (string, error) {
	req, err := http.NewRequest("GET", accountsURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", "Harvest CLI")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("HARVEST_ACCOUNT_ID not set and looking it up failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HARVEST_ACCOUNT_ID not set and looking it up failed: HTTP %d", resp.StatusCode)
	}
	var body struct {
		Accounts []struct {
			ID      int64  `json:"id"`
			Name    string `json:"name"`
			Product string `json:"product"`
		} `json:"accounts"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", fmt.Errorf("HARVEST_ACCOUNT_ID not set and looking it up failed: %w", err)
	}
	var ids, names []string
	for _, a := range body.Accounts {
		if a.Product == "harvest" {
			ids = append(ids, fmt.Sprint(a.ID))
			names = append(names, fmt.Sprintf("%d (%s)", a.ID, a.Name))
		}
	}
	switch len(ids) {
	case 0:
		return "", fmt.Errorf("HARVEST_ACCOUNT_ID not set and the token has no Harvest account")
	case 1:
		return ids[0], nil
	default:
		return "", fmt.Errorf("the token has several Harvest accounts: %s. Set HARVEST_ACCOUNT_ID to one", strings.Join(names, ", "))
	}
}

func loadEnvFile() error {
	// Try ~/.config/harvest/.env first (for tmux/global access)
	if home, err := os.UserHomeDir(); err == nil {
		configPath := filepath.Join(home, ".config", "harvest", ".env")
		if _, err := os.Stat(configPath); err == nil {
			return godotenv.Load(configPath)
		}
	}

	// Try current directory
	if err := godotenv.Load(); err == nil {
		return nil
	}

	// Try to find .env in parent directories (up to 5 levels)
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	for i := 0; i < 5; i++ {
		envPath := filepath.Join(dir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			return godotenv.Load(envPath)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return fmt.Errorf(".env file not found")
}
