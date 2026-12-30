import { ApiError, api } from "./client";
import type { components } from "./schema";

type Upload =
	components["schemas"]["internal_modules_library_track_adapter_http.uploadResponse"];
export type CoverOwner =
	| "tracks"
	| "playlists"
	| "collections"
	| "radio-stations";

export async function uploadCover(kind: CoverOwner, id: string, file: File) {
	const base = `/${kind}/${encodeURIComponent(id)}/cover`;
	const upload = (
		await api<Upload>(`${base}/uploads`, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({ filename: file.name }),
		})
	).data;
	if (!upload.upload_url || !upload.file_id)
		throw new Error("Could not start cover upload");
	const response = await fetch(upload.upload_url, {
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
	await api(`${base}/uploads/${encodeURIComponent(upload.file_id)}/confirm`, {
		method: "POST",
	});
}

export async function removeCover(kind: CoverOwner, id: string) {
	await api(`/${kind}/${encodeURIComponent(id)}/cover`, { method: "DELETE" });
}
