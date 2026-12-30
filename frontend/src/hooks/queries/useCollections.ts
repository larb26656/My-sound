import {
	type QueryClient,
	useMutation,
	useQuery,
	useQueryClient,
} from "@tanstack/react-query";
import type {
	AddCollectionTrackInput,
	Collection,
	CreateCollectionInput,
	EditCollectionInput,
} from "#/lib/api/collections";
import {
	addTrackToCollection,
	createCollection,
	deleteCollection,
	editCollection,
	getCollection,
	listCollections,
	removeTrackFromCollection,
} from "#/lib/api/collections";
import { uploadCover } from "#/lib/api/covers";
import { collectionKeys, playlistKeys, trackKeys } from "#/lib/query-keys";

/**
 * Refresh every view that shows a Track's Collection or the cover derived
 * from it.
 */
function invalidateMemberships(client: QueryClient) {
	return Promise.all([
		client.invalidateQueries({ queryKey: collectionKeys.all }),
		client.invalidateQueries({ queryKey: trackKeys.all }),
		client.invalidateQueries({ queryKey: playlistKeys.all }),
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

/** The Collection exists, but uploading its cover failed. */
export class CollectionCoverError extends Error {
	constructor(
		readonly collection: Collection,
		cause: unknown,
	) {
		super(cause instanceof Error ? cause.message : "Could not upload cover", {
			cause,
		});
	}
}

/**
 * Creates a Collection and uploads its optional cover. Pass `created` to
 * retry after a CollectionCoverError without creating a duplicate.
 */
export function useCreateCollection() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: async ({
			values,
			cover,
			created,
		}: {
			values: CreateCollectionInput;
			cover?: File;
			created?: Collection;
		}) => {
			const collection = created
				? await editCollection(created.id, values)
				: await createCollection(values);
			if (!cover) return collection;
			try {
				await uploadCover("collections", collection.id, cover);
			} catch (cause) {
				throw new CollectionCoverError(collection, cause);
			}
			return collection;
		},
		onSettled: () =>
			client.invalidateQueries({ queryKey: collectionKeys.lists() }),
	});
}

export function useEditCollection(collectionId: string) {
	const client = useQueryClient();
	return useMutation({
		mutationFn: (values: EditCollectionInput) =>
			editCollection(collectionId, values),
		// Tracks carry their Collection's name and type.
		onSuccess: () => invalidateMemberships(client),
	});
}

/**
 * Deletes a Collection. `onDeleted` runs before the deleted detail leaves the
 * cache, so the caller can navigate away from it first.
 */
export function useDeleteCollection(
	collectionId: string,
	onDeleted: () => Promise<void>,
) {
	const client = useQueryClient();
	return useMutation({
		mutationFn: () => deleteCollection(collectionId),
		onSuccess: async () => {
			client.setQueryData<Collection[]>(collectionKeys.lists(), (list) =>
				list?.filter((collection) => collection.id !== collectionId),
			);
			await Promise.all([
				client.invalidateQueries({ queryKey: collectionKeys.lists() }),
				client.invalidateQueries({ queryKey: trackKeys.all }),
				client.invalidateQueries({ queryKey: playlistKeys.all }),
				client.invalidateQueries({ queryKey: playlistKeys.all }),
			]);
			await onDeleted();
			client.removeQueries({ queryKey: collectionKeys.detail(collectionId) });
		},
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
