import { api } from "@/lib/api-client";
import { SwrTestProvider } from "@/test/swr-provider";
import { renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useTasks } from "./use-tasks";

// Mock API client
vi.mock("@/lib/api-client", () => ({
	api: {
		getTasks: vi.fn(),
		createTask: vi.fn(),
		updateTask: vi.fn(),
		deleteTask: vi.fn(),
		toggleTaskCompleted: vi.fn(),
		toggleTaskImportant: vi.fn(),
	},
}));

describe("useTasks", () => {
	const listId = "list-1";
	const mockTasks = [
		{
			id: "1",
			title: "Task 1",
			completed: false,
			important: false,
			listId: listId,
			createdAt: "2024-01-01",
			updatedAt: "2024-01-01",
		},
		{
			id: "2",
			title: "Task 2",
			completed: true,
			important: true,
			listId: listId,
			createdAt: "2024-01-02",
			updatedAt: "2024-01-02",
		},
	];

	beforeEach(() => {
		vi.resetAllMocks();
	});

	afterEach(() => {
		vi.clearAllMocks();
	});

	it("should fetch and return tasks for a list", async () => {
		vi.mocked(api.getTasks).mockResolvedValueOnce({ tasks: mockTasks });

		const { result } = renderHook(() => useTasks(listId), {
			wrapper: SwrTestProvider,
		});

		// Initially loading
		expect(result.current.isLoading).toBe(true);
		expect(result.current.tasks).toEqual([]);

		// Wait for data
		await waitFor(() => {
			expect(result.current.isLoading).toBe(false);
		});

		expect(result.current.tasks).toEqual(mockTasks);
		expect(api.getTasks).toHaveBeenCalledWith(listId);
	});

	it("should return empty tasks when listId is null", async () => {
		const { result } = renderHook(() => useTasks(null), {
			wrapper: SwrTestProvider,
		});

		expect(result.current.isLoading).toBe(false);
		expect(result.current.tasks).toEqual([]);
		expect(api.getTasks).not.toHaveBeenCalled();
	});

	it("should handle fetch error", async () => {
		const error = new Error("Failed to fetch tasks");
		vi.mocked(api.getTasks).mockRejectedValueOnce(error);

		const { result } = renderHook(() => useTasks(listId), {
			wrapper: SwrTestProvider,
		});

		await waitFor(() => {
			expect(result.current.error).toBeDefined();
		});

		expect(result.current.error?.message).toBe("Failed to fetch tasks");
	});

	it("should create a task", async () => {
		const newTask = {
			id: "3",
			title: "New Task",
			completed: false,
			important: false,
			listId: listId,
			createdAt: "2024-01-03",
			updatedAt: "2024-01-03",
		};
		vi.mocked(api.getTasks).mockResolvedValueOnce({ tasks: mockTasks });
		vi.mocked(api.createTask).mockResolvedValueOnce(newTask);

		const { result } = renderHook(() => useTasks(listId), {
			wrapper: SwrTestProvider,
		});

		await waitFor(() => {
			expect(result.current.isLoading).toBe(false);
		});

		await result.current.createTask({ title: "New Task" });

		expect(api.createTask).toHaveBeenCalledWith(listId, { title: "New Task" });
	});

	it("should not create task when listId is null", async () => {
		vi.mocked(api.getTasks).mockResolvedValueOnce({ tasks: [] });

		const { result } = renderHook(() => useTasks(null), {
			wrapper: SwrTestProvider,
		});

		await waitFor(() => {
			expect(result.current.isLoading).toBe(false);
		});

		const task = await result.current.createTask({ title: "New Task" });

		expect(task).toBeNull();
		expect(api.createTask).not.toHaveBeenCalled();
	});

	it("should update a task", async () => {
		const updatedTask = { ...mockTasks[0], title: "Updated Task" };
		vi.mocked(api.getTasks).mockResolvedValueOnce({ tasks: mockTasks });
		vi.mocked(api.updateTask).mockResolvedValueOnce(updatedTask);

		const { result } = renderHook(() => useTasks(listId), {
			wrapper: SwrTestProvider,
		});

		await waitFor(() => {
			expect(result.current.isLoading).toBe(false);
		});

		await result.current.updateTask("1", { title: "Updated Task" });

		expect(api.updateTask).toHaveBeenCalledWith("1", { title: "Updated Task" });
	});

	it("should delete a task", async () => {
		vi.mocked(api.getTasks).mockResolvedValueOnce({ tasks: mockTasks });
		vi.mocked(api.deleteTask).mockResolvedValueOnce(undefined);

		const { result } = renderHook(() => useTasks(listId), {
			wrapper: SwrTestProvider,
		});

		await waitFor(() => {
			expect(result.current.isLoading).toBe(false);
		});

		await result.current.deleteTask("1");

		expect(api.deleteTask).toHaveBeenCalledWith("1");
	});

	it("should toggle task completed status", async () => {
		const toggledTask = { ...mockTasks[0], completed: true };
		vi.mocked(api.getTasks).mockResolvedValueOnce({ tasks: mockTasks });
		vi.mocked(api.toggleTaskCompleted).mockResolvedValueOnce(toggledTask);

		const { result } = renderHook(() => useTasks(listId), {
			wrapper: SwrTestProvider,
		});

		await waitFor(() => {
			expect(result.current.isLoading).toBe(false);
		});

		await result.current.toggleCompleted("1");

		expect(api.toggleTaskCompleted).toHaveBeenCalledWith("1");
	});

	it("should toggle task important status", async () => {
		const toggledTask = { ...mockTasks[0], important: true };
		vi.mocked(api.getTasks).mockResolvedValueOnce({ tasks: mockTasks });
		vi.mocked(api.toggleTaskImportant).mockResolvedValueOnce(toggledTask);

		const { result } = renderHook(() => useTasks(listId), {
			wrapper: SwrTestProvider,
		});

		await waitFor(() => {
			expect(result.current.isLoading).toBe(false);
		});

		await result.current.toggleImportant("1");

		expect(api.toggleTaskImportant).toHaveBeenCalledWith("1");
	});
});
