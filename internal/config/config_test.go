package config

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func accountsServer(t *testing.T, body string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	old := accountsURL
	accountsURL = srv.URL
	t.Cleanup(func() { accountsURL = old })
	t.Setenv("HOME", t.TempDir())
	t.Chdir(t.TempDir())
	t.Setenv("HARVEST_TOKEN", "tok")
	t.Setenv("HARVEST_ACCOUNT_ID", "")
}

func TestLoadLooksUpTheOnlyHarvestAccount(t *testing.T) {
	accountsServer(t, `{"accounts":[
		{"id":111,"name":"Plans","product":"forecast"},
		{"id":222,"name":"Example Co","product":"harvest"}]}`)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HarvestAccountID != "222" {
		t.Fatalf("account id = %q, want 222", cfg.HarvestAccountID)
	}
}

func TestLoadAsksWhichAccountWhenThereAreSeveral(t *testing.T) {
	accountsServer(t, `{"accounts":[
		{"id":222,"name":"Example Co","product":"harvest"},
		{"id":333,"name":"Other Co","product":"harvest"}]}`)
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "HARVEST_ACCOUNT_ID") ||
		!strings.Contains(err.Error(), "333 (Other Co)") {
		t.Fatalf("err = %v, want one naming the accounts and HARVEST_ACCOUNT_ID", err)
	}
}

func TestLoadUsesTheGivenAccountWithoutALookup(t *testing.T) {
	accountsServer(t, `not json`)
	t.Setenv("HARVEST_ACCOUNT_ID", "444")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HarvestAccountID != "444" {
		t.Fatalf("account id = %q, want 444", cfg.HarvestAccountID)
	}
}
