import {
	useInfiniteQuery,
	useMutation,
	useQueryClient,
} from "@tanstack/react-query";
import type {
	CollectionTrackSort,
	ReorderCollectionTracksInput,
} from "#/lib/api/collections";
import { getCollection, reorderCollectionTracks } from "#/lib/api/collections";
import { collectionKeys } from "#/lib/query-keys";

/** Loads a Collection with its Tracks sorted; idle while `sort` is undefined. */
export function useSortedCollection(
	id: string,
	sort?: CollectionTrackSort,
	pageSize?: number,
) {
	return useInfiniteQuery({
		queryKey: collectionKeys.sortedDetail(id, sort ?? {}, pageSize),
		queryFn: ({ pageParam }) =>
			getCollection(id, { ...sort, pageSize, cursor: pageParam }),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (page) => page.nextCursor || undefined,
		enabled: !!id && !!sort,
	});
}

export function useReorderCollectionTracks(collectionId: string) {
	const client = useQueryClient();
	const queryKey = collectionKeys.detail(collectionId);
	return useMutation({
		mutationFn: (values: ReorderCollectionTracksInput) =>
			reorderCollectionTracks(collectionId, values),
		onSuccess: async () => {
			await client.invalidateQueries({ queryKey });
		},
		// A conflict means membership changed elsewhere, so show the current list.
		onError: () => client.invalidateQueries({ queryKey }),
	});
}

/** Reload a Collection's manual and sorted views together. */
export function useRefreshCollection(collectionId: string) {
	const client = useQueryClient();
	return () =>
		client.refetchQueries({
			queryKey: collectionKeys.detail(collectionId),
			type: "active",
		});
}
