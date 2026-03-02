// List types
export interface List {
	id: string;
	name: string;
	createdAt: string;
	updatedAt: string;
}

export interface CreateListRequest {
	name: string;
}

export interface UpdateListRequest {
	name: string;
}

export interface ListsResponse {
	lists: List[];
}

// Task types
export interface Task {
	id: string;
	title: string;
	completed: boolean;
	important: boolean;
	dueDate?: string;
	listId: string;
	createdAt: string;
	updatedAt: string;
}

export interface CreateTaskRequest {
	title: string;
	dueDate?: string;
}

export interface UpdateTaskRequest {
	title: string;
	dueDate?: string;
}

export interface TasksResponse {
	tasks: Task[];
}

// Health types
export interface HealthResponse {
	status: string;
	version: string;
}
