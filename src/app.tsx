import { ListSidebar } from "@/components/lists/list-sidebar";
import { TaskList } from "@/components/tasks/task-list";
import { Button } from "@/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogHeader,
	DialogTitle,
	DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import type { List } from "@/lib/api-types";
import { useLists } from "@/lib/hooks/use-lists";
import { Plus } from "lucide-react";
import { useEffect, useState } from "react";

function useAutoSelectFirstList(
	lists: List[],
	isLoading: boolean,
	selectedId: string | null,
	onSelect: (id: string) => void,
) {
	useEffect(() => {
		if (!isLoading && lists.length > 0 && !selectedId) {
			onSelect(lists[0].id);
		}
	}, [isLoading, lists, selectedId, onSelect]);
}

function MobileListSelector({
	lists,
	selectedList,
	selectedId,
	onSelect,
	onCreate,
}: {
	lists: List[];
	selectedList?: List;
	selectedId: string | null;
	onSelect: (id: string) => void;
	onCreate: (name: string) => Promise<void>;
}) {
	const [isOpen, setIsOpen] = useState(false);
	const [newName, setNewName] = useState("");
	const [error, setError] = useState<string | null>(null);
	const [isCreating, setIsCreating] = useState(false);

	const handleCreate = async () => {
		if (!newName.trim()) return;
		setError(null);
		setIsCreating(true);
		try {
			await onCreate(newName.trim());
			setNewName("");
			setIsOpen(false);
		} catch (err) {
			setError(err instanceof Error ? err.message : "Failed to create list");
		} finally {
			setIsCreating(false);
		}
	};

	const selectList = (id: string) => {
		onSelect(id);
		setIsOpen(false);
	};

	return (
		<div className="md:hidden fixed top-0 left-0 right-0 h-14 border-b bg-background flex items-center px-4 z-10">
			<Dialog open={isOpen} onOpenChange={setIsOpen}>
				<DialogTrigger asChild>
					<Button variant="outline" size="sm">
						{selectedList?.name || "Select List"}
					</Button>
				</DialogTrigger>
				<DialogContent>
					<DialogHeader>
						<DialogTitle>Your Lists</DialogTitle>
						<DialogDescription>Select a list or create a new one.</DialogDescription>
					</DialogHeader>
					<div className="space-y-2 max-h-60 overflow-auto">
						{lists.map((list) => (
							<Button
								key={list.id}
								variant={selectedId === list.id ? "default" : "outline"}
								className="w-full justify-start"
								onClick={() => selectList(list.id)}
							>
								{list.name}
							</Button>
						))}
					</div>
					<div className="space-y-2 mt-4">
						<div className="flex gap-2">
							<Input
								value={newName}
								onChange={(e) => setNewName(e.target.value)}
								placeholder="New list name"
								onKeyDown={(e) => e.key === "Enter" && handleCreate()}
								disabled={isCreating}
							/>
							<Button onClick={handleCreate} size="icon" disabled={isCreating}>
								<Plus className="h-4 w-4" />
							</Button>
						</div>
						{error && <p className="text-sm text-red-500">{error}</p>}
					</div>
				</DialogContent>
			</Dialog>
		</div>
	);
}

function EmptyState() {
	return (
		<div className="h-full flex flex-col items-center justify-center text-muted-foreground">
			<p className="text-lg">No list selected</p>
			<p className="text-sm">Create a list to get started</p>
		</div>
	);
}

function App() {
	const { lists, isLoading, createList } = useLists();
	const [selectedId, setSelectedId] = useState<string | null>(null);

	useAutoSelectFirstList(lists, isLoading, selectedId, setSelectedId);

	const selectedList = lists.find((l) => l.id === selectedId);

	return (
		<div className="h-screen flex bg-background">
			<div className="hidden md:block">
				<ListSidebar selectedListId={selectedId} onSelectList={setSelectedId} />
			</div>

			<MobileListSelector
				lists={lists}
				selectedList={selectedList}
				selectedId={selectedId}
				onSelect={setSelectedId}
				onCreate={async (name) => {
					const list = await createList({ name });
					setSelectedId(list.id);
				}}
			/>

			<div className="flex-1 p-4 md:p-6 pt-20 md:pt-6 overflow-hidden">
				{selectedList ? (
					<TaskList listId={selectedList.id} listName={selectedList.name} />
				) : (
					<EmptyState />
				)}
			</div>
		</div>
	);
}

export default App;
