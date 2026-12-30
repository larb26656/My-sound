// @vitest-environment jsdom
import { screen, within } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import {
	album,
	cleanupRoute,
	renderAt,
	show,
	stubApi,
} from "#/features/collections/test-helpers";
import { okJson } from "#/lib/api/test-helpers";

const playlistTracks = [
	{
		id: "song",
		title: "Song",
		artist: "Artist",
		state: "ready",
		duration_seconds: 120,
		cover_url: null,
		display_cover_url: "/media/album",
		collection: { id: album.id, name: album.name, type: album.type },
	},
	{
		id: "episode",
		title: "Episode",
		artist: "Host",
		state: "ready",
		duration_seconds: 180,
		cover_url: null,
		display_cover_url: "/media/show",
		collection: { id: show.id, name: show.name, type: show.type },
	},
	{
		id: "single",
		title: "Single",
		artist: "Solo",
		state: "ready",
		duration_seconds: 90,
		cover_url: "/media/own",
		display_cover_url: "/media/own",
		collection: null,
	},
];

afterEach(cleanupRoute);

test("playlist tracks show Collection details and keep cover fallback", async () => {
	stubApi({
		"GET /api/v1/playlists/mix": () =>
			okJson({
				id: "mix",
				name: "Mix",
				cover_url: "/media/playlist",
				tracks: playlistTracks,
			}),
		"GET /api/v1/tracks/song": () => okJson(playlistTracks[0]),
		"GET /api/v1/tracks/episode": () => okJson(playlistTracks[1]),
		"GET /api/v1/tracks/single": () => okJson(playlistTracks[2]),
	});
	await renderAt("/playlist/mix");

	const rows = await screen.findAllByRole("listitem");
	expect(within(rows[0]).getByText(/Night Drive/)).toBeTruthy();
	expect(within(rows[1]).getByText(/Weekly Talk/)).toBeTruthy();
	expect(within(rows[2]).queryByText(/Night Drive|Weekly Talk/)).toBeNull();
	expect(rows[0].querySelector("img")?.getAttribute("src")).toBe(
		"/media/album",
	);
	expect(rows[1].querySelector("img")?.getAttribute("src")).toBe("/media/show");
	expect(rows[2].querySelector("img")?.getAttribute("src")).toBe("/media/own");
});
