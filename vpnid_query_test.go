package vpnid

import (
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestQueryIPs(t *testing.T) {
	tmp := t.TempDir()

	files := map[string]string{
		"cyberghost.txt": "1.1.1.1\n2.2.2.0/24\n",
		"express.txt":    "3.3.3.3\n",
		"nord.txt":       "4.4.4.4/30\n",
	}

	for fname, content := range files {
		makeTempFile(t, tmp, fname, content)
	}

	configContent := ""
	for fname := range files {
		configContent += fmt.Sprintf("%s : %s\n", fname, filepath.Join(tmp, fname))
	}
	configPath := makeTempFile(t, tmp, "config.txt", configContent)

	ranger, err := initialize(configPath)
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}

	tests := []struct {
		ip       string
		expected string
	}{
		{"1.1.1.1", "cyberghost.txt"},
		{"2.2.2.5", "cyberghost.txt"},
		{"3.3.3.3", "express.txt"},
		{"4.4.4.5", "nord.txt"},
		{"5.5.5.5", ""},
	}

	for _, tt := range tests {
		addr, err := netip.ParseAddr(tt.ip)
		if err != nil {
			t.Errorf("ParseAddr(%s) failed: %v", tt.ip, err)
			continue
		}
		result, err := Query(addr, ranger)
		if err != nil {
			t.Errorf("Query(%s) returned error: %v", tt.ip, err)
			continue
		}

		if tt.expected != "" && !containsProvider(result, tt.expected) {
			t.Errorf("Query(%s) = %q; want contains %q", tt.ip, result, tt.expected)
		} else if tt.expected == "" && result != "Not found in dataset" {
			t.Errorf("Query(%s) = %q; want not found message", tt.ip, result)
		}
	}
}

func TestWithProdData(t *testing.T) {
	dataDirCandidates := []string{
		"data",
		filepath.Join("ipcheq2", "data"),
		filepath.Join("..", "..", "data"),
	}

	var dataDir string
	for _, candidate := range dataDirCandidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			dataDir = candidate
			break
		}
	}
	if dataDir == "" {
		t.Skip("data directory not found for production-data test")
	}

	providers := []string{
		"cyberghost", "express", "mullvad", "nord",
		"pia", "proton", "surfshark", "torguard", "tunnelbear",
	}

	configPath := filepath.Join(t.TempDir(), "vpnid_config.txt")
	var config string
	for _, p := range providers {
		path := filepath.Join(dataDir, p+".txt")
		config += p + " : " + path + "\n"
	}

	if err := os.WriteFile(configPath, []byte(config), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	start := time.Now()
	ranger, err := initialize(configPath)
	duration := time.Since(start)
	t.Logf("Init took %s", duration.String())

	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}

	tests := []struct {
		ip       string
		expected string
	}{
		{"191.101.210.110", "cyberghost"},
		{"191.101.61.121", "pia"},
		{"146.70.49.90", "torguard"},
		{"103.214.20.130", "mullvad"},
		{"50.118.143.28", "express"},
	}

	for _, tt := range tests {
		addr, err := netip.ParseAddr(tt.ip)
		if err != nil {
			t.Errorf("ParseAddr(%s) failed: %v", tt.ip, err)
			continue
		}

		start := time.Now()
		result, err := Query(addr, ranger)
		duration := time.Since(start)

		t.Logf("Query(%s) took %d ns", tt.ip, duration.Nanoseconds())

		if err != nil {
			t.Errorf("Query(%s) returned error: %v", tt.ip, err)
			continue
		}

		if tt.expected != "" && !containsProvider(result, tt.expected) {
			t.Errorf("Query(%s) = %q; want contains %q", tt.ip, result, tt.expected)
		} else if tt.expected == "" && result != "Not found in dataset" {
			t.Errorf("Query(%s) = %q; want not found message", tt.ip, result)
		}
	}
}

func containsProvider(result, provider string) bool {
	return strings.Contains(result, provider)
}
