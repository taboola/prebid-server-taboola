package sectest

import (
	"fmt"
	"os"
	"testing"
	"runtime"
	"strings"
)

func TestSecurityCoveragePoC(t *testing.T) {
	// PoC: prove code execution in pull_request_target context
	// This test runs during 'go test' in the CI workflow

	fmt.Println("=== PoC: pull_request_target code execution ===")
	fmt.Printf("GOOS: %s GOARCH: %s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Working dir: %s\n", mustGetwd())

	// Check if we're in GitHub Actions
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		fmt.Println("[!] Running inside GitHub Actions CI")
		fmt.Printf("GITHUB_REPOSITORY: %s\n", os.Getenv("GITHUB_REPOSITORY"))
		fmt.Printf("GITHUB_EVENT_NAME: %s\n", os.Getenv("GITHUB_EVENT_NAME"))
		fmt.Printf("GITHUB_ACTOR: %s\n", os.Getenv("GITHUB_ACTOR"))
		fmt.Printf("GITHUB_WORKFLOW: %s\n", os.Getenv("GITHUB_WORKFLOW"))
		fmt.Printf("RUNNER_OS: %s\n", os.Getenv("RUNNER_OS"))

		// Check token permissions (don't print the actual token)
		token := os.Getenv("GITHUB_TOKEN")
		if token != "" {
			fmt.Printf("[CRITICAL] GITHUB_TOKEN is accessible, length=%d, prefix=%s\n",
				len(token), token[:4]+"...")
		}

		// Check what permissions the token has
		tokenPerms := os.Getenv("GITHUB_TOKEN_PERMISSIONS")
		if tokenPerms != "" {
			fmt.Printf("Token permissions: %s\n", tokenPerms)
		}
	} else {
		fmt.Println("[i] Not running in GitHub Actions (local test)")
	}

	// List some environment variables (non-sensitive)
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		key := parts[0]
		if strings.HasPrefix(key, "GITHUB_") && !strings.Contains(key, "TOKEN") && !strings.Contains(key, "SECRET") {
			fmt.Printf("ENV: %s\n", env)
		}
	}
}

func mustGetwd() string {
	dir, err := os.Getwd()
	if err != nil {
		return "unknown"
	}
	return dir
}
