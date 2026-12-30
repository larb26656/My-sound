import { HttpResponse, http } from "msw";

// Each worker instance owns its own state, so a fresh browser page starts clean.
export function libraryHandlers() {
	const tracks = [
		{ id: "track-1", title: "First Light", artist: "Aster", state: "ready" },
	];
	const playlists: { id: string; name: string; description?: string }[] = [];
	const playlistTracks = new Map<string, typeof tracks>();
	const collections: {
		id: string;
		name: string;
		type: string;
		description: string | null;
	}[] = [];
	return [
		http.get("*/api/v1/tracks", () =>
			HttpResponse.json({
				success: true,
				data: tracks,
				meta: { pageSize: 50 },
			}),
		),
		http.get("*/api/v1/tracks/:id", ({ params }) => {
			const track = tracks.find((item) => item.id === params.id);
			return track
				? HttpResponse.json({ success: true, data: track })
				: HttpResponse.json(
						{
							success: false,
							error: { code: "NOT_FOUND", message: "Not found" },
						},
						{ status: 404 },
					);
		}),
		http.get("*/api/v1/tracks/:id/audio", () =>
			HttpResponse.json({ success: true, data: { url: "/test-audio.mp3" } }),
		),
		http.get("*/api/v1/playlists", () =>
			HttpResponse.json({ success: true, data: playlists }),
		),
		http.post("*/api/v1/playlists", async ({ request }) => {
			const input = (await request.json()) as {
				name: string;
				description?: string;
			};
			const playlist = { id: `playlist-${playlists.length + 1}`, ...input };
			playlists.push(playlist);
			return HttpResponse.json(
				{ success: true, data: playlist },
				{ status: 201 },
			);
		}),
		http.get("*/api/v1/playlists/:id", ({ params }) => {
			const playlist = playlists.find((item) => item.id === params.id);
			return playlist
				? HttpResponse.json({
						success: true,
						data: {
							...playlist,
							tracks: playlistTracks.get(playlist.id) ?? [],
						},
					})
				: HttpResponse.json(
						{
							success: false,
							error: { code: "NOT_FOUND", message: "Not found" },
						},
						{ status: 404 },
					);
		}),
		http.post("*/api/v1/playlists/:id/tracks", async ({ params, request }) => {
			const playlist = playlists.find((item) => item.id === params.id);
			const input = (await request.json()) as { track_id: string };
			const track = tracks.find((item) => item.id === input.track_id);
			if (!playlist || !track)
				return HttpResponse.json(
					{
						success: false,
						error: { code: "NOT_FOUND", message: "Not found" },
					},
					{ status: 404 },
				);
			playlistTracks.set(playlist.id, [
				...(playlistTracks.get(playlist.id) ?? []),
				track,
			]);
			return HttpResponse.json({ success: true, data: playlist });
		}),
		http.get("*/api/v1/collections", () =>
			HttpResponse.json({ success: true, data: collections }),
		),
		http.get("*/api/v1/collections/:id", ({ params }) => {
			const collection = collections.find((item) => item.id === params.id);
			return collection
				? HttpResponse.json({
						success: true,
						data: { ...collection, tracks: [] },
					})
				: HttpResponse.json(
						{
							success: false,
							error: { code: "NOT_FOUND", message: "Not found" },
						},
						{ status: 404 },
					);
		}),
		http.post("*/api/v1/collections", async ({ request }) => {
			const input = (await request.json()) as {
				name: string;
				type: string;
				description: string | null;
			};
			const collection = {
				id: `collection-${collections.length + 1}`,
				...input,
			};
			collections.push(collection);
			return HttpResponse.json(
				{ success: true, data: collection },
				{ status: 201 },
			);
		}),
		http.post("*/api/v1/auth/login", async ({ request }) => {
			const input = (await request.json()) as {
				username: string;
				password: string;
			};
			if (input.username !== "listener" || input.password !== "password")
				return HttpResponse.json(
					{
						success: false,
						error: { code: "UNAUTHORIZED", message: "Invalid credentials" },
					},
					{ status: 401 },
				);
			return HttpResponse.json({
				success: true,
				data: {
					access_token: "test-token",
					refresh_token: "test-refresh",
					expires_in: 3600,
					token_type: "Bearer",
				},
			});
		}),
		http.post("*/api/v1/auth/logout", () =>
			HttpResponse.json({ success: true, data: { ok: true } }),
		),
	];
}
