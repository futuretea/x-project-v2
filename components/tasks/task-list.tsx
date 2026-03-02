import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { ScrollArea } from "@/components/ui/scroll-area";
import { useTasks } from "@/lib/hooks/use-tasks";
import { TaskInput } from "./task-input";
import { TaskItem } from "./task-item";

interface TaskListProps {
	listId: string;
	listName: string;
}

export function TaskList({ listId, listName }: TaskListProps) {
	const { tasks, isLoading, toggleCompleted, toggleImportant, deleteTask } = useTasks(listId);

	// Sort: incomplete first, then important, then by createdAt
	const sortedTasks = [...tasks].sort((a, b) => {
		if (a.completed !== b.completed) return a.completed ? 1 : -1;
		if (a.important !== b.important) return a.important ? -1 : 1;
		return new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime();
	});

	return (
		<Card className="flex flex-col h-full">
			<CardHeader>
				<CardTitle>{listName}</CardTitle>
			</CardHeader>
			<CardContent className="flex-1 flex flex-col gap-4">
				<TaskInput listId={listId} />

				{isLoading && (
					<div className="text-center text-muted-foreground py-8">Loading tasks...</div>
				)}
				{!isLoading && sortedTasks.length === 0 && (
					<div className="text-center text-muted-foreground py-8">No tasks yet. Add one above!</div>
				)}
				{!isLoading && sortedTasks.length > 0 && (
					<ScrollArea className="flex-1 -mx-6 px-6">
						<div className="space-y-2">
							{sortedTasks.map((task) => (
								<TaskItem
									key={task.id}
									task={task}
									onToggleCompleted={toggleCompleted}
									onToggleImportant={toggleImportant}
									onDelete={deleteTask}
								/>
							))}
						</div>
					</ScrollArea>
				)}
			</CardContent>
		</Card>
	);
}
