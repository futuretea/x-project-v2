import { api } from "@/lib/api-client";
import type { CreateListRequest, List, UpdateListRequest } from "@/lib/api-types";
import useSWR, { mutate } from "swr";

const LISTS_KEY = "lists";

export const invalidateLists = () => mutate(LISTS_KEY);

export function useLists() {
	const {
		data,
		error,
		isLoading,
		mutate: revalidate,
	} = useSWR(LISTS_KEY, () => api.getLists(), { revalidateOnFocus: false });

	const updateLists = (updater: (lists: List[]) => List[]) => {
		revalidate((current) => ({ lists: updater(current?.lists || []) }), { revalidate: true });
	};

	const createList = async (data: CreateListRequest) => {
		const list = await api.createList(data);
		updateLists((lists) => [...lists, list]);
		return list;
	};

	const updateList = async (id: string, data: UpdateListRequest) => {
		const list = await api.updateList(id, data);
		updateLists((lists) => lists.map((l) => (l.id === id ? list : l)));
		return list;
	};

	const deleteList = async (id: string) => {
		await api.deleteList(id);
		updateLists((lists) => lists.filter((l) => l.id !== id));
	};

	return {
		lists: data?.lists || [],
		isLoading,
		error,
		createList,
		updateList,
		deleteList,
		mutate: revalidate,
	};
}
