import { api } from "./client";
import { cursorParams, nextCursor } from "./cursor";
import type { components, paths } from "./schema";

type Schemas = components["schemas"];
export type Playlist =
	Schemas["internal_modules_playlist_adapter_http.playlistResponse"];
export type PlaylistDetail =
	Schemas["internal_modules_playlist_adapter_http.detailResponse"];
export type PlaylistTrack =
	Schemas["github_com_larb26656_My-sound_backend_internal_modules_library_api.PlaylistTrack"];
export type CreatePlaylistInput =
	Schemas["internal_modules_playlist_adapter_http.playlistRequest"];
export type PlaylistListOptions = NonNullable<
	paths["/api/v1/playlists"]["get"]["parameters"]["query"]
>;
export type PlaylistDetailOptions = NonNullable<
	paths["/api/v1/playlists/{id}"]["get"]["parameters"]["query"]
>;

const json = (body: unknown): RequestInit => ({
	method: "POST",
	headers: { "Content-Type": "application/json" },
	body: JSON.stringify(body),
});

export async function listPlaylists(options: PlaylistListOptions = {}) {
	const query = cursorParams(options).toString();
	const result = await api<Playlist[], unknown>(
		`/playlists${query ? `?${query}` : ""}`,
	);
	return { playlists: result.data, nextCursor: nextCursor(result.meta) };
}

export async function getPlaylist(
	id: string,
	options: PlaylistDetailOptions = {},
) {
	const query = cursorParams(options).toString();
	const result = await api<PlaylistDetail, unknown>(
		`/playlists/${encodeURIComponent(id)}${query ? `?${query}` : ""}`,
	);
	return { detail: result.data, nextCursor: nextCursor(result.meta) };
}

export async function createPlaylist(values: CreatePlaylistInput) {
	return (await api<Playlist>("/playlists", json(values))).data;
}

export async function addTrackToPlaylist(playlistId: string, trackId: string) {
	return (
		await api<Playlist>(
			`/playlists/${encodeURIComponent(playlistId)}/tracks`,
			json({ track_id: trackId }),
		)
	).data;
}

export type EditPlaylistInput =
	Schemas["internal_modules_playlist_adapter_http.editRequest"];

export async function editPlaylist(id: string, values: EditPlaylistInput) {
	return (
		await api<Playlist>(`/playlists/${encodeURIComponent(id)}`, {
			method: "PATCH",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(values),
		})
	).data;
}
