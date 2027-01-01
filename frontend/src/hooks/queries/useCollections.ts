import {
	type InfiniteData,
	useInfiniteQuery,
	useMutation,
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
import { collectionKeys } from "#/lib/query-keys";
import { invalidateLibrary } from "./invalidate-library";

type CollectionListPage = Awaited<ReturnType<typeof listCollections>>;
type CollectionDetailPage = Awaited<ReturnType<typeof getCollection>>;

export function useCollections(pageSize?: number) {
	return useInfiniteQuery({
		queryKey: collectionKeys.list(pageSize),
		queryFn: ({ pageParam }) =>
			listCollections({ pageSize, cursor: pageParam }),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (page) => page.nextCursor || undefined,
	});
}

export function useCollection(id: string, pageSize?: number) {
	return useInfiniteQuery({
		queryKey: collectionKeys.detailPage(id, pageSize),
		queryFn: ({ pageParam }) =>
			getCollection(id, { pageSize, cursor: pageParam }),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (page) => page.nextCursor || undefined,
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
		onSuccess: async (saved) => {
			const queryKey = collectionKeys.detail(collectionId);
			// Apply the edit to the manual and sorted views at once, so the next
			// opening picks the new type's default sort even before a refetch.
			await client.cancelQueries({ queryKey });
			client.setQueriesData<InfiniteData<CollectionDetailPage>>(
				{ queryKey },
				(data) =>
					data && {
						...data,
						pages: data.pages.map((page) => ({
							...page,
							detail: { ...page.detail, ...saved },
						})),
					},
			);
			// Tracks carry their Collection's name and type.
			await invalidateLibrary(client);
		},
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
			client.setQueriesData<InfiniteData<CollectionListPage>>(
				{ queryKey: collectionKeys.lists() },
				(data) =>
					data && {
						...data,
						pages: data.pages.map((page) => ({
							...page,
							collections: page.collections.filter(
								(collection) => collection.id !== collectionId,
							),
						})),
					},
			);
			await invalidateLibrary(client, { collections: collectionKeys.lists() });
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
		onSettled: () => invalidateLibrary(client),
	});
}

export function useRemoveTrackFromCollection(collectionId: string) {
	const client = useQueryClient();
	return useMutation({
		mutationFn: (trackId: string) =>
			removeTrackFromCollection(collectionId, trackId),
		onSettled: () => invalidateLibrary(client),
	});
}
