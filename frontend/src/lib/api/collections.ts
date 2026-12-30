import { api } from "./client";
import type { components, paths } from "./schema";

type Schemas = components["schemas"];
export type Collection =
	Schemas["internal_modules_library_collection_adapter_http.collectionResponse"];
export type CollectionDetail =
	Schemas["internal_modules_library_collection_adapter_http.collectionDetailResponse"];
export type CollectionTrack =
	Schemas["internal_modules_library_collection_adapter_http.collectionTrackResponse"];
export type AddCollectionTrackInput =
	Schemas["internal_modules_library_collection_adapter_http.addTrackRequest"];
export type CollectionType = Collection["type"];
export type CreateCollectionInput =
	Schemas["internal_modules_library_collection_adapter_http.createCollectionRequest"];
export type EditCollectionInput =
	Schemas["internal_modules_library_collection_adapter_http.editCollectionRequest"];

export async function listCollections() {
	return (await api<Collection[]>("/collections")).data;
}

const collectionPath = (id: string) => `/collections/${encodeURIComponent(id)}`;

export type CollectionTrackSort = NonNullable<
	paths["/api/v1/collections/{id}"]["get"]["parameters"]["query"]
>;
export type ReorderCollectionTracksInput =
	Schemas["internal_modules_library_collection_adapter_http.reorderTracksRequest"];

/** Without a sort, Tracks come back in manual order. */
export async function getCollection(id: string, sort?: CollectionTrackSort) {
	const params = new URLSearchParams();
	for (const [field, direction] of Object.entries(sort ?? {})) {
		if (direction) params.set(field, direction);
	}
	const query = params.toString();
	return (
		await api<CollectionDetail>(
			`${collectionPath(id)}${query ? `?${query}` : ""}`,
		)
	).data;
}

export async function reorderCollectionTracks(
	id: string,
	values: ReorderCollectionTracksInput,
) {
	return (
		await api<CollectionDetail>(`${collectionPath(id)}/track-order`, {
			method: "PUT",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(values),
		})
	).data;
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
