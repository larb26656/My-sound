import { api } from "./client";
import { cursorParams, nextCursor } from "./cursor";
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
export type CollectionListOptions = NonNullable<
	paths["/api/v1/collections"]["get"]["parameters"]["query"]
>;
export type CollectionTrackSort = Pick<
	NonNullable<paths["/api/v1/collections/{id}"]["get"]["parameters"]["query"]>,
	"titleSort" | "addedAtSort" | "durationSort"
>;
export type CollectionDetailOptions = CollectionTrackSort &
	NonNullable<paths["/api/v1/collections/{id}"]["get"]["parameters"]["query"]>;
export type ReorderCollectionTracksInput =
	Schemas["internal_modules_library_collection_adapter_http.reorderTracksRequest"];

export async function listCollections(options: CollectionListOptions = {}) {
	const query = cursorParams(options).toString();
	const result = await api<Collection[], unknown>(
		`/collections${query ? `?${query}` : ""}`,
	);
	return { collections: result.data, nextCursor: nextCursor(result.meta) };
}

const collectionPath = (id: string) => `/collections/${encodeURIComponent(id)}`;

function collectionDetailParams(options: CollectionDetailOptions = {}) {
	const params = cursorParams(options);
	for (const field of ["titleSort", "addedAtSort", "durationSort"] as const) {
		const direction = options[field];
		if (direction) params.set(field, direction);
	}
	return params;
}

/** Without a sort, Tracks come back in manual order. */
export async function getCollection(
	id: string,
	options: CollectionDetailOptions = {},
) {
	const query = collectionDetailParams(options).toString();
	const result = await api<CollectionDetail, unknown>(
		`${collectionPath(id)}${query ? `?${query}` : ""}`,
	);
	return { detail: result.data, nextCursor: nextCursor(result.meta) };
}

export async function reorderCollectionTracks(
	id: string,
	values: ReorderCollectionTracksInput,
) {
	const result = await api<CollectionDetail, unknown>(
		`${collectionPath(id)}/track-order`,
		{
			method: "PUT",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(values),
		},
	);
	return { detail: result.data, nextCursor: nextCursor(result.meta) };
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
