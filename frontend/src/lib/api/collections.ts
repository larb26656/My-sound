import { api } from "./client";
import type { components } from "./schema";

type Schemas = components["schemas"];
export type Collection =
	Schemas["internal_modules_collection_adapter_http.collectionResponse"];
export type CollectionType = Collection["type"];
export type CreateCollectionInput =
	Schemas["internal_modules_collection_adapter_http.createCollectionRequest"];

export async function listCollections() {
	return (await api<Collection[]>("/collections")).data;
}

export async function getCollection(id: string) {
	return (await api<Collection>(`/collections/${encodeURIComponent(id)}`)).data;
}

export async function createCollection(values: CreateCollectionInput) {
	return (
		await api<Collection>("/collections", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(values),
		})
	).data;
}
