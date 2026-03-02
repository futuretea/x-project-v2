import { api } from "@/lib/api-client";
import type { CreateTaskRequest, Task, UpdateTaskRequest } from "@/lib/api-types";
import useSWR from "swr";

const getTasksKey = (listId: string) => `tasks-${listId}`;

export function useTasks(listId: string | null) {
	const key = listId ? getTasksKey(listId) : null;
	const {
		data,
		error,
		isLoading,
		mutate: revalidate,
	} = useSWR(key, () => (listId ? api.getTasks(listId) : null), { revalidateOnFocus: false });

	const updateTasks = (updater: (tasks: Task[]) => Task[], shouldRevalidate = true) => {
		revalidate((current) => ({ tasks: updater(current?.tasks || []) }), {
			revalidate: shouldRevalidate,
		});
	};

	const createTask = async (data: CreateTaskRequest) => {
		if (!listId) return null;
		const task = await api.createTask(listId, data);
		updateTasks((tasks) => [...tasks, task]);
		return task;
	};

	const updateTask = async (taskId: string, data: UpdateTaskRequest) => {
		const task = await api.updateTask(taskId, data);
		updateTasks((tasks) => tasks.map((t) => (t.id === taskId ? task : t)));
		return task;
	};

	const deleteTask = async (taskId: string) => {
		await api.deleteTask(taskId);
		updateTasks((tasks) => tasks.filter((t) => t.id !== taskId));
	};

	const toggleCompleted = async (taskId: string) => {
		const task = await api.toggleTaskCompleted(taskId);
		updateTasks((tasks) => tasks.map((t) => (t.id === taskId ? task : t)), false);
		return task;
	};

	const toggleImportant = async (taskId: string) => {
		const task = await api.toggleTaskImportant(taskId);
		updateTasks((tasks) => tasks.map((t) => (t.id === taskId ? task : t)), false);
		return task;
	};

	return {
		tasks: data?.tasks || [],
		isLoading,
		error,
		createTask,
		updateTask,
		deleteTask,
		toggleCompleted,
		toggleImportant,
		mutate: revalidate,
	};
}
