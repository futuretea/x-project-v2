import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import type { Task } from "@/lib/api-types";
import { cn } from "@/lib/utils";
import { format } from "date-fns";
import { Calendar, Star, Trash2 } from "lucide-react";

interface TaskItemProps {
	task: Task;
	onToggleCompleted: (id: string) => void;
	onToggleImportant: (id: string) => void;
	onDelete: (id: string) => void;
}

export function TaskItem({ task, onToggleCompleted, onToggleImportant, onDelete }: TaskItemProps) {
	const isOverdue = task.dueDate && !task.completed && new Date(task.dueDate) < new Date();

	return (
		<div
			className={cn(
				"group flex items-center gap-3 p-3 rounded-lg border bg-card transition-all",
				task.important && "border-yellow-500/30",
			)}
		>
			<Checkbox checked={task.completed} onCheckedChange={() => onToggleCompleted(task.id)} />

			<div className="flex-1 min-w-0">
				<span
					className={cn("block truncate", task.completed && "line-through text-muted-foreground")}
				>
					{task.title}
				</span>

				{task.dueDate && (
					<span
						className={cn(
							"text-xs flex items-center gap-1 mt-1",
							isOverdue ? "text-red-500" : "text-muted-foreground",
						)}
					>
						<Calendar className="h-3 w-3" />
						{format(new Date(task.dueDate), "MMM d")}
					</span>
				)}
			</div>

			<Button
				variant="ghost"
				size="icon"
				onClick={() => onToggleImportant(task.id)}
				className={cn(
					"h-8 w-8 opacity-0 group-hover:opacity-100 transition-opacity",
					task.important && "opacity-100 text-yellow-500",
				)}
			>
				<Star className="h-4 w-4" fill={task.important ? "currentColor" : "none"} />
			</Button>

			<Button
				variant="ghost"
				size="icon"
				onClick={() => onDelete(task.id)}
				className="h-8 w-8 opacity-0 group-hover:opacity-100 transition-opacity text-muted-foreground hover:text-destructive"
			>
				<Trash2 className="h-4 w-4" />
			</Button>
		</div>
	);
}
