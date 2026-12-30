import { ApiError, api } from "./client";
import type { components, paths } from "./schema";

type Schemas = components["schemas"];
export type Track =
	Schemas["internal_modules_library_track_adapter_http.trackResponse"];
export type TrackCollection =
	Schemas["internal_modules_library_track_adapter_http.trackCollectionResponse"];
export type CreateTrackInput =
	Schemas["internal_modules_library_track_adapter_http.createRequest"];
export type EditTrackInput =
	Schemas["internal_modules_library_track_adapter_http.editMetadataRequest"];
export type TrackUpload =
	Schemas["internal_modules_library_track_adapter_http.uploadResponse"];
export type TrackAudio =
	Schemas["internal_modules_library_track_adapter_http.audioResponse"];
export type TrackListOptions = NonNullable<
	paths["/api/v1/tracks"]["get"]["parameters"]["query"]
>;

const trackPath = (id: string) => `/tracks/${encodeURIComponent(id)}`;
const json = (method: string, body: unknown): RequestInit => ({
	method,
	headers: { "Content-Type": "application/json" },
	body: JSON.stringify(body),
});

export async function listTracks(options: TrackListOptions = {}) {
	const params = new URLSearchParams();
	if (options.cursor) params.set("cursor", options.cursor);
	if (options.pageSize !== undefined)
		params.set("pageSize", String(options.pageSize));
	const query = params.toString();
	const result = await api<Track[], unknown>(
		`/tracks${query ? `?${query}` : ""}`,
	);
	const meta = result.meta;
	const nextCursor =
		typeof meta === "object" &&
		meta !== null &&
		"nextCursor" in meta &&
		typeof meta.nextCursor === "string"
			? meta.nextCursor
			: undefined;
	return { tracks: result.data, nextCursor };
}

export async function getTrack(id: string) {
	return (await api<Track>(trackPath(id))).data;
}
export async function createTrack(values: CreateTrackInput) {
	return (await api<Track>("/tracks", json("POST", values))).data;
}
export async function editTrack(id: string, values: EditTrackInput) {
	return (await api<Track>(`${trackPath(id)}/metadata`, json("PUT", values)))
		.data;
}
export async function deleteTrack(id: string) {
	await api<void>(trackPath(id), { method: "DELETE" });
}
export async function startTrackUpload(id: string, filename: string) {
	return (
		await api<TrackUpload>(
			`${trackPath(id)}/audio/uploads`,
			json("POST", { filename }),
		)
	).data;
}
export async function putTrackAudio(url: string, file: File) {
	const response = await fetch(url, {
		method: "PUT",
		body: file,
		credentials: "omit",
	});
	if (!response.ok)
		throw new ApiError(
			"UPLOAD_FAILED",
			`Upload failed (${response.status})`,
			response.status,
		);
}
export async function confirmTrackUpload(id: string, fileId: string) {
	return (
		await api<Track>(
			`${trackPath(id)}/audio/uploads/${encodeURIComponent(fileId)}/confirm`,
			{ method: "POST" },
		)
	).data;
}
export async function getTrackAudio(id: string) {
	return (await api<TrackAudio>(`${trackPath(id)}/audio`)).data;
}
