import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { CreateCollectionInput } from "#/lib/api/collections";
import {
	createCollection,
	getCollection,
	listCollections,
} from "#/lib/api/collections";
import { collectionKeys } from "#/lib/query-keys";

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
