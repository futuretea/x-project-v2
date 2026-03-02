package e2e_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Health API", func() {
	var client *http.Client

	BeforeEach(func() {
		client = &http.Client{
			Timeout: 10 * time.Second,
		}
	})

	Describe("GET /health", func() {
		Context("when server is running", func() {
			It("should return status ok", func() {
				url := fmt.Sprintf("%s/health", BaseURL)

				resp, err := client.Get(url)
				Expect(err).NotTo(HaveOccurred(), "Server should be running for E2E tests")
				defer func() { _ = resp.Body.Close() }()

				Expect(resp.StatusCode).To(Equal(http.StatusOK))
			})

			It("should return valid JSON response", func() {
				url := fmt.Sprintf("%s/health", BaseURL)

				resp, err := client.Get(url)
				Expect(err).NotTo(HaveOccurred(), "Server should be running for E2E tests")
				defer func() { _ = resp.Body.Close() }()

				// x-project-v2 returns direct JSON (not wrapped like GoFrame)
				var result struct {
					Status  string `json:"status"`
					Version string `json:"version"`
				}

				err = json.NewDecoder(resp.Body).Decode(&result)
				Expect(err).NotTo(HaveOccurred())
				Expect(result.Status).To(Equal("ok"))
				Expect(result.Version).NotTo(BeEmpty())
			})

			It("should have correct content-type header", func() {
				url := fmt.Sprintf("%s/health", BaseURL)

				resp, err := client.Get(url)
				Expect(err).NotTo(HaveOccurred(), "Server should be running for E2E tests")
				defer func() { _ = resp.Body.Close() }()

				contentType := resp.Header.Get("Content-Type")
				Expect(contentType).To(ContainSubstring("application/json"))
			})
		})

		Context("when testing CORS", func() {
			It("should allow cross-origin requests", func() {
				url := fmt.Sprintf("%s/health", BaseURL)

				req, err := http.NewRequest("OPTIONS", url, nil)
				Expect(err).NotTo(HaveOccurred())

				req.Header.Set("Origin", "http://localhost:3000")
				req.Header.Set("Access-Control-Request-Method", "GET")

				resp, err := client.Do(req)
				Expect(err).NotTo(HaveOccurred(), "Server should be running for E2E tests")
				defer func() { _ = resp.Body.Close() }()

				// CORS headers should be present
				Expect(resp.Header.Get("Access-Control-Allow-Origin")).NotTo(BeEmpty())
			})
		})
	})
})
