import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useTasks } from "@/lib/hooks/use-tasks";
import { Plus } from "lucide-react";
import { useState } from "react";

interface TaskInputProps {
	listId: string;
}

export function TaskInput({ listId }: TaskInputProps) {
	const [title, setTitle] = useState("");
	const { createTask, isLoading } = useTasks(listId);

	const handleSubmit = async (e: React.FormEvent) => {
		e.preventDefault();
		if (!title.trim()) return;

		await createTask({ title: title.trim() });
		setTitle("");
	};

	return (
		<form onSubmit={handleSubmit} className="flex gap-2">
			<Input
				value={title}
				onChange={(e) => setTitle(e.target.value)}
				placeholder="Add a new task..."
				disabled={isLoading}
				className="flex-1"
			/>
			<Button type="submit" disabled={!title.trim() || isLoading}>
				<Plus className="h-4 w-4 mr-1" />
				Add
			</Button>
		</form>
	);
}
