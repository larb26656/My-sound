import { HttpResponse, http } from "msw";
import type { Collection, CollectionTrack } from "#/lib/api/collections";

// Each worker instance owns its own state, so a fresh browser page starts clean.
export function libraryHandlers() {
	const tracks = [
		{
			id: "track-1",
			title: "First Light",
			artist: "Aster",
			state: "ready",
			duration_seconds: 180,
		},
		{
			id: "track-2",
			title: "Evening Sky",
			artist: "Aster",
			state: "ready",
			duration_seconds: 180,
		},
	];
	const progress = new Map<
		string,
		{ trackId: string; positionSeconds: number; updatedAt: string }
	>();
	const latestProgress = () =>
		[...progress.values()]
			.filter((item) => item.positionSeconds > 0)
			.sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))[0] ?? null;
	const playlists: { id: string; name: string; description?: string }[] = [];
	const playlistTracks = new Map<string, typeof tracks>();
	const collectionTracks = new Map<string, typeof tracks>();
	const collections: Collection[] = [];
	const collectionTrack = (
		track: (typeof tracks)[number],
		position: number,
	): CollectionTrack => ({
		...track,
		state: "ready",
		position,
		added_at: "2026-01-01T00:00:00Z",
		duration_seconds: 120,
		cover_url: null,
		display_cover_url: null,
	});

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
		http.get("*/api/v1/playback", () => {
			const latest = latestProgress();
			return latest
				? HttpResponse.json({ success: true, data: latest })
				: HttpResponse.json(
						{
							success: false,
							error: { code: "NOT_FOUND", message: "Not found" },
						},
						{ status: 404 },
					);
		}),
		http.get("*/api/v1/tracks/:id/progress", ({ params }) => {
			const saved = progress.get(String(params.id));
			return saved
				? HttpResponse.json({ success: true, data: saved })
				: HttpResponse.json(
						{
							success: false,
							error: { code: "NOT_FOUND", message: "Not found" },
						},
						{ status: 404 },
					);
		}),
		http.put("*/api/v1/tracks/:id/progress", async ({ params, request }) => {
			const id = String(params.id);
			if (!tracks.some((track) => track.id === id))
				return HttpResponse.json(
					{
						success: false,
						error: { code: "NOT_FOUND", message: "Not found" },
					},
					{ status: 404 },
				);
			const input = (await request.json()) as { positionSeconds: number };
			const saved = {
				trackId: id,
				positionSeconds: input.positionSeconds,
				updatedAt: new Date().toISOString(),
			};
			progress.set(id, saved);
			return HttpResponse.json({ success: true, data: saved });
		}),
		http.delete("*/api/v1/tracks/:id/progress", ({ params }) => {
			const id = String(params.id);
			if (!tracks.some((track) => track.id === id))
				return HttpResponse.json(
					{
						success: false,
						error: { code: "NOT_FOUND", message: "Not found" },
					},
					{ status: 404 },
				);
			progress.delete(id);
			return new HttpResponse(null, { status: 204 });
		}),
		http.get("*/api/v1/playlists", () =>
			HttpResponse.json({
				success: true,
				data: playlists,
				meta: { pageSize: 10 },
			}),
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
		http.patch("*/api/v1/playlists/:id", async ({ params, request }) => {
			const playlist = playlists.find((item) => item.id === params.id);
			if (!playlist) return new HttpResponse(null, { status: 404 });
			Object.assign(playlist, await request.json());
			return HttpResponse.json({ success: true, data: playlist });
		}),
		http.get("*/api/v1/playlists/:id", ({ params }) => {
			const playlist = playlists.find((item) => item.id === params.id);
			return playlist
				? HttpResponse.json({
						success: true,
						data: {
							...playlist,
							track_ids: (playlistTracks.get(playlist.id) ?? []).map(
								(track) => track.id,
							),
							tracks: playlistTracks.get(playlist.id) ?? [],
						},
						meta: { pageSize: 10 },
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
			HttpResponse.json({
				success: true,
				data: collections,
				meta: { pageSize: 10 },
			}),
		),
		http.get("*/api/v1/collections/:id", ({ params }) => {
			const collection = collections.find((item) => item.id === params.id);
			return collection
				? HttpResponse.json({
						success: true,
						data: {
							...collection,
							track_ids: (collectionTracks.get(collection.id) ?? []).map(
								(track) => track.id,
							),
							tracks: (collectionTracks.get(collection.id) ?? []).map(
								collectionTrack,
							),
						},
						meta: { pageSize: 10 },
					})
				: HttpResponse.json(
						{
							success: false,
							error: { code: "NOT_FOUND", message: "Not found" },
						},
						{ status: 404 },
					);
		}),
		http.post(
			"*/api/v1/collections/:id/tracks",
			async ({ params, request }) => {
				const input = (await request.json()) as { track_id: string };
				const track = tracks.find((item) => item.id === input.track_id);
				if (!track) return new HttpResponse(null, { status: 404 });
				const id = String(params.id);
				const members = collectionTracks.get(id) ?? [];
				collectionTracks.set(id, [...members, track]);
				return HttpResponse.json(
					{
						success: true,
						data: collectionTrack(track, members.length),
					},
					{ status: 201 },
				);
			},
		),
		http.put(
			"*/api/v1/collections/:id/track-order",
			async ({ params, request }) => {
				const id = String(params.id);
				const input = (await request.json()) as { track_ids: string[] };
				const members = collectionTracks.get(id) ?? [];
				collectionTracks.set(
					id,
					input.track_ids
						.map((trackId) => members.find((track) => track.id === trackId))
						.filter((track): track is (typeof tracks)[number] => !!track),
				);
				const collection = collections.find((item) => item.id === id);
				return HttpResponse.json({
					success: true,
					data: {
						...collection,
						track_ids: (collectionTracks.get(id) ?? []).map(
							(track) => track.id,
						),
						tracks: (collectionTracks.get(id) ?? []).map(collectionTrack),
					},
					meta: { pageSize: 10 },
				});
			},
		),
		http.delete("*/api/v1/collections/:id/tracks/:trackId", ({ params }) => {
			const id = String(params.id);
			collectionTracks.set(
				id,
				(collectionTracks.get(id) ?? []).filter(
					(track) => track.id !== params.trackId,
				),
			);
			return new HttpResponse(null, { status: 204 });
		}),
		http.post("*/api/v1/collections", async ({ request }) => {
			const input = (await request.json()) as {
				name: string;
				type: Collection["type"];
				description: string | null;
			};
			const collection = {
				id: `collection-${collections.length + 1}`,
				cover_url: null,
				created_at: "2026-01-01T00:00:00Z",
				updated_at: "2026-01-01T00:00:00Z",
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
