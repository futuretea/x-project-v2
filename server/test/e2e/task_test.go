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

var _ = Describe("Task API", func() {
	var client *http.Client
	var createdListID string
	var createdTaskID string

	BeforeEach(func() {
		client = &http.Client{
			Timeout: 10 * time.Second,
		}

		// Create a list for task tests
		url := fmt.Sprintf("%s/api/lists", BaseURL)
		payload := map[string]string{"name": "Task Test List"}
		body, _ := json.Marshal(payload)

		resp, err := client.Post(url, "application/json", bytes.NewBuffer(body))
		Expect(err).NotTo(HaveOccurred())

		var result struct {
			ID string `json:"id"`
		}
		err = json.NewDecoder(resp.Body).Decode(&result)
		Expect(err).NotTo(HaveOccurred())
		resp.Body.Close()
		createdListID = result.ID
	})

	AfterEach(func() {
		// Cleanup: delete task and list
		if createdTaskID != "" {
			url := fmt.Sprintf("%s/api/tasks/%s", BaseURL, createdTaskID)
			req, _ := http.NewRequest("DELETE", url, nil)
			_, _ = client.Do(req)
			createdTaskID = ""
		}
		if createdListID != "" {
			url := fmt.Sprintf("%s/api/lists/%s", BaseURL, createdListID)
			req, _ := http.NewRequest("DELETE", url, nil)
			_, _ = client.Do(req)
			createdListID = ""
		}
	})

	Describe("POST /api/lists/:id/tasks", func() {
		It("should create a new task", func() {
			url := fmt.Sprintf("%s/api/lists/%s/tasks", BaseURL, createdListID)
			payload := map[string]string{
				"title": "E2E Test Task",
			}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(url, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			Expect(resp.StatusCode).To(Equal(http.StatusCreated))

			var result struct {
				ID        string `json:"id"`
				Title     string `json:"title"`
				Completed bool   `json:"completed"`
				Important bool   `json:"important"`
				ListID    string `json:"listId"`
			}
			err = json.NewDecoder(resp.Body).Decode(&result)
			Expect(err).NotTo(HaveOccurred())
			Expect(result.Title).To(Equal("E2E Test Task"))
			Expect(result.Completed).To(BeFalse())
			Expect(result.Important).To(BeFalse())
			Expect(result.ListID).To(Equal(createdListID))
			Expect(result.ID).NotTo(BeEmpty())

			createdTaskID = result.ID
		})
	})

	Describe("GET /api/lists/:id/tasks", func() {
		It("should return tasks for a list", func() {
			// Create a task first
			createURL := fmt.Sprintf("%s/api/lists/%s/tasks", BaseURL, createdListID)
			payload := map[string]string{
				"title": "Filter Test Task",
			}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(createURL, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			var createResult struct {
				ID string `json:"id"`
			}
			err = json.NewDecoder(resp.Body).Decode(&createResult)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()
			createdTaskID = createResult.ID

			// Get tasks by list
			getURL := fmt.Sprintf("%s/api/lists/%s/tasks", BaseURL, createdListID)
			resp, err = client.Get(getURL)
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			var result struct {
				Tasks []struct {
					ID     string `json:"id"`
					Title  string `json:"title"`
					ListID string `json:"listId"`
				} `json:"tasks"`
			}
			err = json.NewDecoder(resp.Body).Decode(&result)
			Expect(err).NotTo(HaveOccurred())
			Expect(len(result.Tasks)).To(BeNumerically(">=", 1))

			// All tasks should belong to our list
			for _, task := range result.Tasks {
				Expect(task.ListID).To(Equal(createdListID))
			}
		})
	})

	Describe("GET /api/tasks/:id", func() {
		It("should return a specific task", func() {
			// Create a task first
			createURL := fmt.Sprintf("%s/api/lists/%s/tasks", BaseURL, createdListID)
			payload := map[string]string{
				"title": "Get By ID Test",
			}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(createURL, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			var createResult struct {
				ID string `json:"id"`
			}
			err = json.NewDecoder(resp.Body).Decode(&createResult)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()
			createdTaskID = createResult.ID

			// Get the specific task
			getURL := fmt.Sprintf("%s/api/tasks/%s", BaseURL, createdTaskID)
			resp, err = client.Get(getURL)
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			var result struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			}
			err = json.NewDecoder(resp.Body).Decode(&result)
			Expect(err).NotTo(HaveOccurred())
			Expect(result.ID).To(Equal(createdTaskID))
			Expect(result.Title).To(Equal("Get By ID Test"))
		})
	})

	Describe("PUT /api/tasks/:id", func() {
		It("should update a task", func() {
			// Create a task first
			createURL := fmt.Sprintf("%s/api/lists/%s/tasks", BaseURL, createdListID)
			payload := map[string]string{
				"title": "Original Title",
			}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(createURL, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			var createResult struct {
				ID string `json:"id"`
			}
			err = json.NewDecoder(resp.Body).Decode(&createResult)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()
			createdTaskID = createResult.ID

			// Update the task
			updateURL := fmt.Sprintf("%s/api/tasks/%s", BaseURL, createdTaskID)
			updatePayload := map[string]string{
				"title": "Updated Title",
			}
			updateBody, _ := json.Marshal(updatePayload)

			req, _ := http.NewRequest("PUT", updateURL, bytes.NewBuffer(updateBody))
			req.Header.Set("Content-Type", "application/json")
			resp, err = client.Do(req)
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			var result struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			}
			err = json.NewDecoder(resp.Body).Decode(&result)
			Expect(err).NotTo(HaveOccurred())
			Expect(result.Title).To(Equal("Updated Title"))
		})
	})

	Describe("POST /api/tasks/:id/toggle-completed", func() {
		It("should toggle task completion", func() {
			// Create a task
			createURL := fmt.Sprintf("%s/api/lists/%s/tasks", BaseURL, createdListID)
			payload := map[string]string{
				"title": "Toggle Test",
			}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(createURL, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			var createResult struct {
				ID        string `json:"id"`
				Completed bool   `json:"completed"`
			}
			err = json.NewDecoder(resp.Body).Decode(&createResult)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()
			createdTaskID = createResult.ID
			Expect(createResult.Completed).To(BeFalse())

			// Toggle to completed
			toggleURL := fmt.Sprintf("%s/api/tasks/%s/toggle-completed", BaseURL, createdTaskID)
			req, _ := http.NewRequest("POST", toggleURL, nil)
			resp, err = client.Do(req)
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			var toggleResult struct {
				Completed bool `json:"completed"`
			}
			err = json.NewDecoder(resp.Body).Decode(&toggleResult)
			Expect(err).NotTo(HaveOccurred())
			Expect(toggleResult.Completed).To(BeTrue())

			// Toggle back to not completed
			req, _ = http.NewRequest("POST", toggleURL, nil)
			resp, err = client.Do(req)
			Expect(err).NotTo(HaveOccurred())

			err = json.NewDecoder(resp.Body).Decode(&toggleResult)
			_ = resp.Body.Close()
			Expect(err).NotTo(HaveOccurred())
			Expect(toggleResult.Completed).To(BeFalse())
		})
	})

	Describe("POST /api/tasks/:id/toggle-important", func() {
		It("should toggle task importance", func() {
			// Create a task
			createURL := fmt.Sprintf("%s/api/lists/%s/tasks", BaseURL, createdListID)
			payload := map[string]string{
				"title": "Important Test",
			}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(createURL, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			var createResult struct {
				ID        string `json:"id"`
				Important bool   `json:"important"`
			}
			err = json.NewDecoder(resp.Body).Decode(&createResult)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()
			createdTaskID = createResult.ID
			Expect(createResult.Important).To(BeFalse())

			// Toggle to important
			toggleURL := fmt.Sprintf("%s/api/tasks/%s/toggle-important", BaseURL, createdTaskID)
			req, _ := http.NewRequest("POST", toggleURL, nil)
			resp, err = client.Do(req)
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			var toggleResult struct {
				Important bool `json:"important"`
			}
			err = json.NewDecoder(resp.Body).Decode(&toggleResult)
			Expect(err).NotTo(HaveOccurred())
			Expect(toggleResult.Important).To(BeTrue())
		})
	})

	Describe("DELETE /api/tasks/:id", func() {
		It("should delete a task", func() {
			// Create a task
			createURL := fmt.Sprintf("%s/api/lists/%s/tasks", BaseURL, createdListID)
			payload := map[string]string{
				"title": "To Delete Task",
			}
			body, _ := json.Marshal(payload)

			resp, err := client.Post(createURL, "application/json", bytes.NewBuffer(body))
			Expect(err).NotTo(HaveOccurred())
			var createResult struct {
				ID string `json:"id"`
			}
			err = json.NewDecoder(resp.Body).Decode(&createResult)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()
			taskID := createResult.ID

			// Delete the task
			deleteURL := fmt.Sprintf("%s/api/tasks/%s", BaseURL, taskID)
			req, _ := http.NewRequest("DELETE", deleteURL, nil)
			resp, err = client.Do(req)
			Expect(err).NotTo(HaveOccurred())
			resp.Body.Close()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			// Verify deleted - task should not appear in list tasks
			resp, err = client.Get(fmt.Sprintf("%s/api/lists/%s/tasks", BaseURL, createdListID))
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = resp.Body.Close() }()
			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			var taskResult struct {
				Tasks []struct {
					ID string `json:"id"`
				} `json:"tasks"`
			}
			err = json.NewDecoder(resp.Body).Decode(&taskResult)
			Expect(err).NotTo(HaveOccurred())
			for _, t := range taskResult.Tasks {
				Expect(t.ID).NotTo(Equal(taskID))
			}
		})
	})
})
