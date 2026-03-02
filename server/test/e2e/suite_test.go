package e2e_test

import (
	"os"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// BaseURL is the API server URL for E2E tests
// Set via E2E_BASE_URL environment variable (default: http://localhost:8080)
var BaseURL string

func TestE2E(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Backend E2E Suite")
}

var _ = BeforeSuite(func() {
	// Check for manual URL override
	if url := os.Getenv("E2E_BASE_URL"); url != "" {
		BaseURL = url
	} else {
		BaseURL = "http://localhost:8080"
	}
	GinkgoWriter.Printf("E2E tests targeting: %s\n", BaseURL)
})

var _ = AfterSuite(func() {
	// Cleanup if needed
})
