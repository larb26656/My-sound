import { ApiError, api, isApiError } from "./client";
import type { components } from "./schema";

export type PlaybackProgress =
	components["schemas"]["internal_modules_playback_adapter_http.progressResponse"];

const json = (method: string, body: unknown): RequestInit => ({
	method,
	headers: { "Content-Type": "application/json" },
	body: JSON.stringify(body),
});

const progressPath = (id: string) =>
	`/tracks/${encodeURIComponent(id)}/progress`;

export async function getLatestPlayback() {
	try {
		return (await api<PlaybackProgress>("/playback")).data;
	} catch (error) {
		if (isApiError(error) && error.status === 404) return null;
		throw error;
	}
}

export async function getTrackProgress(id: string) {
	try {
		return (await api<PlaybackProgress>(progressPath(id))).data;
	} catch (error) {
		if (isApiError(error) && error.status === 404) return null;
		throw error;
	}
}

export async function saveTrackProgress(id: string, positionSeconds: number) {
	return (
		await api<PlaybackProgress>(
			progressPath(id),
			json("PUT", { positionSeconds }),
		)
	).data;
}

export async function deleteTrackProgress(id: string) {
	await api<void>(progressPath(id), { method: "DELETE" });
}

export function playbackErrorMessage(error: unknown) {
	return error instanceof ApiError
		? error.message
		: "Could not load continue listening.";
}
