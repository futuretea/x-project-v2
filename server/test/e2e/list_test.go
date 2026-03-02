package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("List API", func() {
	var client *http.Client
	var createdListID string

	BeforeEach(func() {
		client = &http.Client{
			Timeout: 10 * time.Second,
		}
	})

	AfterEach(func() {
		// Cleanup: delete created list if any
		if createdListID != "" {
			url := fmt.Sprintf("%s/api/lists/%s", BaseURL, createdListID)
			req, _ := http.NewRequest("DELETE", url, nil)
			_, _ = client.Do(req)
			createdListID = ""
		}
	})

	Describe("POST /api/lists", func() {
		It("should create a new list", func() {
			url := fmt.Sprintf("%s/api/lists", BaseURL)
			payload := map[string]string{"name": "E2E Test List"}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(url, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			Expect(resp.StatusCode).To(Equal(http.StatusCreated))

			// x-project-v2 returns direct object (not wrapped)
			var result struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}
			err = json.NewDecoder(resp.Body).Decode(&result)
			Expect(err).NotTo(HaveOccurred())
			Expect(result.Name).To(Equal("E2E Test List"))
			Expect(result.ID).NotTo(BeEmpty()) // UUID string

			createdListID = result.ID
		})

		It("should reject empty name", func() {
			url := fmt.Sprintf("%s/api/lists", BaseURL)
			payload := map[string]string{"name": ""}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(url, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			// Chi returns HTTP 400 for validation errors
			Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
		})
	})

	Describe("GET /api/lists", func() {
		It("should return all lists", func() {
			// First create a list
			url := fmt.Sprintf("%s/api/lists", BaseURL)
			payload := map[string]string{"name": "E2E Get Test"}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(url, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			var createResult struct {
				ID string `json:"id"`
			}
			err = json.NewDecoder(resp.Body).Decode(&createResult)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()
			createdListID = createResult.ID

			// Now get all lists
			resp, err = client.Get(url)
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			var result struct {
				Lists []struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"lists"`
			}
			err = json.NewDecoder(resp.Body).Decode(&result)
			Expect(err).NotTo(HaveOccurred())
			Expect(len(result.Lists)).To(BeNumerically(">=", 1))
		})
	})

	Describe("GET /api/lists/:id", func() {
		It("should return a specific list", func() {
			// First create a list
			createURL := fmt.Sprintf("%s/api/lists", BaseURL)
			payload := map[string]string{"name": "E2E Get By ID Test"}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(createURL, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			var createResult struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}
			err = json.NewDecoder(resp.Body).Decode(&createResult)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()
			createdListID = createResult.ID

			// Now get the specific list
			getURL := fmt.Sprintf("%s/api/lists/%s", BaseURL, createdListID)
			resp, err = client.Get(getURL)
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			var result struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}
			err = json.NewDecoder(resp.Body).Decode(&result)
			Expect(err).NotTo(HaveOccurred())
			Expect(result.ID).To(Equal(createdListID))
			Expect(result.Name).To(Equal("E2E Get By ID Test"))
		})

		It("should return 404 for non-existent list", func() {
			url := fmt.Sprintf("%s/api/lists/non-existent-uuid", BaseURL)
			resp, err := client.Get(url)
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
		})
	})

	Describe("PUT /api/lists/:id", func() {
		It("should update a list name", func() {
			// First create a list
			createURL := fmt.Sprintf("%s/api/lists", BaseURL)
			payload := map[string]string{"name": "Original Name"}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(createURL, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			var createResult struct {
				ID string `json:"id"`
			}
			err = json.NewDecoder(resp.Body).Decode(&createResult)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()
			createdListID = createResult.ID

			// Now update
			updateURL := fmt.Sprintf("%s/api/lists/%s", BaseURL, createdListID)
			updatePayload := map[string]string{"name": "Updated Name"}
			updateBody, _ := json.Marshal(updatePayload)

			req, _ := http.NewRequest("PUT", updateURL, bytes.NewBuffer(updateBody))
			req.Header.Set("Content-Type", "application/json")
			resp, err = client.Do(req)
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			var updateResult struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}
			err = json.NewDecoder(resp.Body).Decode(&updateResult)
			Expect(err).NotTo(HaveOccurred())
			Expect(updateResult.Name).To(Equal("Updated Name"))
		})
	})

	Describe("DELETE /api/lists/:id", func() {
		It("should delete a list", func() {
			// First create a list
			createURL := fmt.Sprintf("%s/api/lists", BaseURL)
			payload := map[string]string{"name": "To Delete"}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(createURL, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			var createResult struct {
				ID string `json:"id"`
			}
			err = json.NewDecoder(resp.Body).Decode(&createResult)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()
			listID := createResult.ID

			// Now delete
			deleteURL := fmt.Sprintf("%s/api/lists/%s", BaseURL, listID)
			req, _ := http.NewRequest("DELETE", deleteURL, nil)
			resp, err = client.Do(req)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			// Verify deleted - list should not appear in all lists
			resp, err = client.Get(fmt.Sprintf("%s/api/lists", BaseURL))
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()
			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			var listResult struct {
				Lists []struct {
					ID string `json:"id"`
				} `json:"lists"`
			}
			err = json.NewDecoder(resp.Body).Decode(&listResult)
			Expect(err).NotTo(HaveOccurred())
			for _, l := range listResult.Lists {
				Expect(l.ID).NotTo(Equal(listID))
			}
		})
	})
})
