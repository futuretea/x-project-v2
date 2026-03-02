import { appendAuthToken, getApiBase } from "./api-config";
import type {
	CreateListRequest,
	CreateTaskRequest,
	HealthResponse,
	List,
	ListsResponse,
	Task,
	TasksResponse,
	UpdateListRequest,
	UpdateTaskRequest,
} from "./api-types";

class ApiClient {
	private async fetch<T>(path: string, options?: RequestInit): Promise<T> {
		const url = appendAuthToken(`${getApiBase()}${path}`);
		const response = await fetch(url, {
			...options,
			headers: {
				"Content-Type": "application/json",
				...(options?.headers as Record<string, string>),
			},
			credentials: "include",
		});

		if (!response.ok) {
			const error = await response.json().catch(() => ({ error: "Request failed" }));
			throw new Error(error.error || "Request failed");
		}

		return response.json();
	}

	async getHealth(): Promise<HealthResponse> {
		const url = appendAuthToken(`${getApiBase().replace("/api", "")}/health`);
		const response = await fetch(url);
		return response.json();
	}

	// Lists
	async getLists(): Promise<ListsResponse> {
		return this.fetch<ListsResponse>("/lists");
	}

	async getList(id: string): Promise<List> {
		return this.fetch<List>(`/lists/${id}`);
	}

	async createList(data: CreateListRequest): Promise<List> {
		return this.fetch<List>("/lists", {
			method: "POST",
			body: JSON.stringify(data),
		});
	}

	async updateList(id: string, data: UpdateListRequest): Promise<List> {
		return this.fetch<List>(`/lists/${id}`, {
			method: "PUT",
			body: JSON.stringify(data),
		});
	}

	async deleteList(id: string): Promise<void> {
		await this.fetch(`/lists/${id}`, { method: "DELETE" });
	}

	// Tasks
	async getTasks(listId: string): Promise<TasksResponse> {
		return this.fetch<TasksResponse>(`/lists/${listId}/tasks`);
	}

	async getTask(id: string): Promise<Task> {
		return this.fetch<Task>(`/tasks/${id}`);
	}

	async createTask(listId: string, data: CreateTaskRequest): Promise<Task> {
		return this.fetch<Task>(`/lists/${listId}/tasks`, {
			method: "POST",
			body: JSON.stringify(data),
		});
	}

	async updateTask(id: string, data: UpdateTaskRequest): Promise<Task> {
		return this.fetch<Task>(`/tasks/${id}`, {
			method: "PUT",
			body: JSON.stringify(data),
		});
	}

	async deleteTask(id: string): Promise<void> {
		await this.fetch(`/tasks/${id}`, { method: "DELETE" });
	}

	async toggleTaskCompleted(id: string): Promise<Task> {
		return this.fetch<Task>(`/tasks/${id}/toggle-completed`, {
			method: "POST",
		});
	}

	async toggleTaskImportant(id: string): Promise<Task> {
		return this.fetch<Task>(`/tasks/${id}/toggle-important`, {
			method: "POST",
		});
	}
}

export const api = new ApiClient();
