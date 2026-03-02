import { api } from "@/lib/api-client";
import { SwrTestProvider } from "@/test/swr-provider";
import { renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useLists } from "./use-lists";

// Mock API client
vi.mock("@/lib/api-client", () => ({
	api: {
		getLists: vi.fn(),
		createList: vi.fn(),
		updateList: vi.fn(),
		deleteList: vi.fn(),
	},
}));

describe("useLists", () => {
	const mockLists = [
		{
			id: "1",
			name: "List 1",
			createdAt: "2024-01-01",
			updatedAt: "2024-01-01",
		},
		{
			id: "2",
			name: "List 2",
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

	it("should fetch and return lists", async () => {
		vi.mocked(api.getLists).mockResolvedValueOnce({ lists: mockLists });

		const { result } = renderHook(() => useLists(), {
			wrapper: SwrTestProvider,
		});

		// Initially loading
		expect(result.current.isLoading).toBe(true);
		expect(result.current.lists).toEqual([]);

		// Wait for data
		await waitFor(() => {
			expect(result.current.isLoading).toBe(false);
		});

		expect(result.current.lists).toEqual(mockLists);
		expect(result.current.error).toBeUndefined();
	});

	it("should handle fetch error", async () => {
		const error = new Error("Failed to fetch");
		vi.mocked(api.getLists).mockRejectedValueOnce(error);

		const { result } = renderHook(() => useLists(), {
			wrapper: SwrTestProvider,
		});

		await waitFor(() => {
			expect(result.current.error).toBeDefined();
		});

		expect(result.current.error?.message).toBe("Failed to fetch");
		expect(result.current.isLoading).toBe(false);
	});

	it("should create a list and update cache", async () => {
		const newList = {
			id: "3",
			name: "New List",
			createdAt: "2024-01-03",
			updatedAt: "2024-01-03",
		};
		vi.mocked(api.getLists).mockResolvedValueOnce({ lists: mockLists });
		vi.mocked(api.createList).mockResolvedValueOnce(newList);

		const { result } = renderHook(() => useLists(), {
			wrapper: SwrTestProvider,
		});

		await waitFor(() => {
			expect(result.current.isLoading).toBe(false);
		});

		await result.current.createList({ name: "New List" });

		expect(api.createList).toHaveBeenCalledWith({ name: "New List" });
	});

	it("should update a list", async () => {
		const updatedList = { ...mockLists[0], name: "Updated Name" };
		vi.mocked(api.getLists).mockResolvedValueOnce({ lists: mockLists });
		vi.mocked(api.updateList).mockResolvedValueOnce(updatedList);

		const { result } = renderHook(() => useLists(), {
			wrapper: SwrTestProvider,
		});

		await waitFor(() => {
			expect(result.current.isLoading).toBe(false);
		});

		await result.current.updateList("1", { name: "Updated Name" });

		expect(api.updateList).toHaveBeenCalledWith("1", { name: "Updated Name" });
	});

	it("should delete a list", async () => {
		vi.mocked(api.getLists).mockResolvedValueOnce({ lists: mockLists });
		vi.mocked(api.deleteList).mockResolvedValueOnce(undefined);

		const { result } = renderHook(() => useLists(), {
			wrapper: SwrTestProvider,
		});

		await waitFor(() => {
			expect(result.current.isLoading).toBe(false);
		});

		await result.current.deleteList("1");

		expect(api.deleteList).toHaveBeenCalledWith("1");
	});
});
