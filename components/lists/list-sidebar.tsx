import { Button } from "@/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
	DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Separator } from "@/components/ui/separator";
import { useLists } from "@/lib/hooks/use-lists";
import { cn } from "@/lib/utils";
import { Plus, Trash2 } from "lucide-react";
import { useState } from "react";

interface ListSidebarProps {
	selectedListId: string | null;
	onSelectList: (id: string) => void;
}

export function ListSidebar({ selectedListId, onSelectList }: ListSidebarProps) {
	const { lists, isLoading, createList, deleteList } = useLists();
	const [newListName, setNewListName] = useState("");
	const [isDialogOpen, setIsDialogOpen] = useState(false);
	const [deletingId, setDeletingId] = useState<string | null>(null);
	const [error, setError] = useState<string | null>(null);
	const [isCreating, setIsCreating] = useState(false);

	const handleCreateList = async () => {
		if (!newListName.trim()) return;
		setError(null);
		setIsCreating(true);
		try {
			await createList({ name: newListName });
			setNewListName("");
			setIsDialogOpen(false);
		} catch (err) {
			setError(err instanceof Error ? err.message : "Failed to create list");
		} finally {
			setIsCreating(false);
		}
	};

	const handleDeleteList = async (id: string) => {
		setDeletingId(id);
		try {
			await deleteList(id);
			if (selectedListId === id) {
				onSelectList("");
			}
		} finally {
			setDeletingId(null);
		}
	};

	return (
		<div className="w-64 border-r bg-muted/10 flex flex-col h-full">
			<div className="p-4 border-b">
				<h2 className="font-semibold text-lg">Lists</h2>
			</div>

			<ScrollArea className="flex-1">
				<div className="p-2 space-y-1">
					{isLoading && (
						<div className="text-sm text-muted-foreground p-4 text-center">Loading...</div>
					)}
					{!isLoading && lists.length === 0 && (
						<div className="text-sm text-muted-foreground p-4 text-center">No lists yet</div>
					)}
					{!isLoading &&
						lists.map((list) => (
							<button
								key={list.id}
								onClick={() => onSelectList(list.id)}
								className={cn(
									"group flex items-center justify-between px-3 py-2 rounded-md text-left transition-colors w-full",
									selectedListId === list.id
										? "bg-primary text-primary-foreground"
										: "hover:bg-muted",
								)}
								type="button"
							>
								<span className="truncate flex-1">{list.name}</span>
								<Button
									variant="ghost"
									size="icon"
									className="h-6 w-6 opacity-0 group-hover:opacity-100"
									onClick={(e) => {
										e.stopPropagation();
										handleDeleteList(list.id);
									}}
									disabled={deletingId === list.id}
								>
									<Trash2 className="h-3.5 w-3.5" />
								</Button>
							</button>
						))}
				</div>
			</ScrollArea>

			<Separator />

			<div className="p-4">
				<Dialog open={isDialogOpen} onOpenChange={setIsDialogOpen}>
					<DialogTrigger asChild>
						<Button className="w-full" size="sm">
							<Plus className="h-4 w-4 mr-2" />
							New List
						</Button>
					</DialogTrigger>
					<DialogContent>
						<DialogHeader>
							<DialogTitle>Create New List</DialogTitle>
							<DialogDescription>Enter a name for your new list.</DialogDescription>
						</DialogHeader>
						<div className="space-y-2">
							<Input
								value={newListName}
								onChange={(e) => setNewListName(e.target.value)}
								placeholder="List name"
								onKeyDown={(e) => {
									if (e.key === "Enter") handleCreateList();
								}}
								disabled={isCreating}
							/>
							{error && <p className="text-sm text-red-500">{error}</p>}
						</div>
						<DialogFooter>
							<Button
								variant="outline"
								onClick={() => setIsDialogOpen(false)}
								disabled={isCreating}
							>
								Cancel
							</Button>
							<Button onClick={handleCreateList} disabled={isCreating}>
								{isCreating ? "Creating..." : "Create"}
							</Button>
						</DialogFooter>
					</DialogContent>
				</Dialog>
			</div>
		</div>
	);
}
