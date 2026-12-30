import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type {
	CollectionTrackSort,
	ReorderCollectionTracksInput,
} from "#/lib/api/collections";
import { getCollection, reorderCollectionTracks } from "#/lib/api/collections";
import { collectionKeys } from "#/lib/query-keys";

/** Loads a Collection with its Tracks sorted; idle while `sort` is undefined. */
export function useSortedCollection(id: string, sort?: CollectionTrackSort) {
	return useQuery({
		queryKey: collectionKeys.sortedDetail(id, sort ?? {}),
		queryFn: () => getCollection(id, sort),
		enabled: !!id && !!sort,
	});
}

export function useReorderCollectionTracks(collectionId: string) {
	const client = useQueryClient();
	const queryKey = collectionKeys.detail(collectionId);
	return useMutation({
		mutationFn: (values: ReorderCollectionTracksInput) =>
			reorderCollectionTracks(collectionId, values),
		onSuccess: async (detail) => {
			await client.cancelQueries({ queryKey, exact: true });
			client.setQueryData(queryKey, detail);
			// Cached sorted views still carry the previous positions.
			await client.invalidateQueries({
				queryKey,
				predicate: (query) => query.queryKey.length > queryKey.length,
			});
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
