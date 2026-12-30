import {
	type QueryClient,
	useMutation,
	useQuery,
	useQueryClient,
} from "@tanstack/react-query";
import type {
	AddCollectionTrackInput,
	CreateCollectionInput,
} from "#/lib/api/collections";
import {
	addTrackToCollection,
	createCollection,
	getCollection,
	listCollections,
	removeTrackFromCollection,
} from "#/lib/api/collections";
import { collectionKeys, trackKeys } from "#/lib/query-keys";

/** Refresh every view that shows which Collection a Track belongs to. */
function invalidateMemberships(client: QueryClient) {
	return Promise.all([
		client.invalidateQueries({ queryKey: collectionKeys.all }),
		client.invalidateQueries({ queryKey: trackKeys.all }),
	]);
}

export function useCollections() {
	return useQuery({
		queryKey: collectionKeys.lists(),
		queryFn: listCollections,
	});
}

export function useCollection(id: string) {
	return useQuery({
		queryKey: collectionKeys.detail(id),
		queryFn: () => getCollection(id),
		enabled: !!id,
	});
}

export function useCreateCollection() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: (values: CreateCollectionInput) => createCollection(values),
		onSuccess: () =>
			client.invalidateQueries({ queryKey: collectionKeys.lists() }),
	});
}

/** Adds Tracks one by one and stops at the first failure. */
export function useAddTracksToCollection(collectionId: string) {
	const client = useQueryClient();
	return useMutation({
		mutationFn: async ({
			inputs,
			onAdded,
		}: {
			inputs: AddCollectionTrackInput[];
			onAdded: (trackId: string) => void;
		}) => {
			for (const input of inputs) {
				await addTrackToCollection(collectionId, input);
				onAdded(input.track_id);
			}
		},
		onSettled: () => invalidateMemberships(client),
	});
}

export function useRemoveTrackFromCollection(collectionId: string) {
	const client = useQueryClient();
	return useMutation({
		mutationFn: (trackId: string) =>
			removeTrackFromCollection(collectionId, trackId),
		onSettled: () => invalidateMemberships(client),
	});
}
