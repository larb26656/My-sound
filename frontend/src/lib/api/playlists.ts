import { api } from "./client";
import type { components } from "./schema";

type Schemas = components["schemas"];
export type Playlist =
	Schemas["internal_modules_playlist_adapter_http.playlistResponse"];
export type PlaylistDetail =
	Schemas["internal_modules_playlist_adapter_http.detailResponse"];
export type CreatePlaylistInput =
	Schemas["internal_modules_playlist_adapter_http.playlistRequest"];

const json = (body: unknown): RequestInit => ({
	method: "POST",
	headers: { "Content-Type": "application/json" },
	body: JSON.stringify(body),
});

export async function listPlaylists() {
	return (await api<Playlist[]>("/playlists")).data;
}

export async function getPlaylist(id: string) {
	return (await api<PlaylistDetail>(`/playlists/${encodeURIComponent(id)}`))
		.data;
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
