import { api } from "./client";
import type { components } from "./schema";

type Schemas = components["schemas"];
export type Collection =
	Schemas["internal_modules_collection_adapter_http.collectionResponse"];
export type CollectionDetail =
	Schemas["internal_modules_collection_adapter_http.collectionDetailResponse"];
export type CollectionTrack =
	Schemas["internal_modules_collection_adapter_http.collectionTrackResponse"];
export type AddCollectionTrackInput =
	Schemas["internal_modules_collection_adapter_http.addTrackRequest"];
export type CollectionType = Collection["type"];
export type CreateCollectionInput =
	Schemas["internal_modules_collection_adapter_http.createCollectionRequest"];
export type EditCollectionInput =
	Schemas["internal_modules_collection_adapter_http.editCollectionRequest"];

export async function listCollections() {
	return (await api<Collection[]>("/collections")).data;
}

const collectionPath = (id: string) => `/collections/${encodeURIComponent(id)}`;

export async function getCollection(id: string) {
	return (await api<CollectionDetail>(collectionPath(id))).data;
}

export async function editCollection(id: string, values: EditCollectionInput) {
	return (
		await api<Collection>(collectionPath(id), {
			method: "PATCH",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(values),
		})
	).data;
}

export async function deleteCollection(id: string) {
	await api<void>(collectionPath(id), { method: "DELETE" });
}

export async function addTrackToCollection(
	id: string,
	values: AddCollectionTrackInput,
) {
	return (
		await api<CollectionTrack>(`${collectionPath(id)}/tracks`, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(values),
		})
	).data;
}

export async function removeTrackFromCollection(id: string, trackId: string) {
	await api<void>(
		`${collectionPath(id)}/tracks/${encodeURIComponent(trackId)}`,
		{ method: "DELETE" },
	);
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
