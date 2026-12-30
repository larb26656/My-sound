// @vitest-environment jsdom
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { failJson, okJson } from "#/lib/api/test-helpers";
import type { Track } from "#/lib/api/tracks";
import { album, cleanupRoute, renderAt, show, stubApi } from "./test-helpers";

const FALLBACK = "/media/album";
const OWN = "/media/own";
const PLAYLIST = "/media/playlist";
const membership = { id: album.id, name: album.name, type: album.type };

function track(id: string, title: string, own: string | null): Track {
	return {
		id,
		title,
		artist: "Artist",
		state: "ready",
		duration_seconds: 120,
		cover_url: own,
		display_cover_url: own ?? FALLBACK,
		collection: membership,
	};
}

const tracks = [
	track("own", "Covered", OWN),
	track("fallback", "Borrowed", null),
	{
		...track("none", "Bare", null),
		display_cover_url: null,
		collection: null,
	},
];
const expected = [OWN, FALLBACK, null];

function stubLibrary(extra: Parameters<typeof stubApi>[0] = {}) {
	return stubApi({
		"GET /api/v1/tracks": () => okJson(tracks),
		"GET /api/v1/tracks?pageSize=30": () => okJson(tracks),
		"GET /api/v1/playlists": () => okJson([]),
		"GET /api/v1/playlists/mix": () =>
			okJson({ id: "mix", name: "Mix", cover_url: PLAYLIST, tracks }),
		"GET /api/v1/tracks/fallback": () => okJson(tracks[1]),
		"GET /api/v1/tracks/fallback/audio": () => okJson({ url: "/media/audio" }),
		...extra,
	});
}

const coverIn = (element: Element | null | undefined) =>
	element?.querySelector("img")?.getAttribute("src") ?? null;

const playerButton = () =>
	screen.findByRole("button", { name: "Open player for Borrowed" });

beforeEach(() => {
	vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue();
});
afterEach(cleanupRoute);

describe("track covers", () => {
	test("recent sounds show the display cover or the default image", async () => {
		stubLibrary();
		await renderAt("/");

		const section = within(
			await screen.findByRole("region", { name: "Recent Sounds" }),
		);
		await section.findByText("Covered");
		const cards = section.getAllByRole("button");
		expect(cards.map(coverIn)).toEqual(expected);
		expect(cards[2].querySelector("svg")).toBeTruthy();
	});

	test("the tracks page shows the display cover or the default image", async () => {
		stubLibrary();
		await renderAt("/tracks");

		const rows = await screen.findAllByRole("listitem");
		expect(rows.map(coverIn)).toEqual(expected);
		expect(rows[2].querySelector("span[aria-hidden] svg")).toBeTruthy();
	});

	test("playlist tracks show the display cover beside the playlist's own", async () => {
		stubLibrary();
		await renderAt("/playlist/mix");

		const rows = await screen.findAllByRole("listitem");
		expect(rows.map(coverIn)).toEqual(expected);
		const heading = screen.getByRole("heading", { name: "Mix" });
		expect(coverIn(heading.parentElement)).toBe(PLAYLIST);
	});

	test("the mobile track options show the display cover", async () => {
		stubLibrary();
		await renderAt("/tracks");

		const [, mobile] = await screen.findAllByRole("button", {
			name: "Options for Borrowed",
		});
		await userEvent.click(mobile);
		expect(coverIn(await screen.findByRole("dialog"))).toBe(FALLBACK);
	});

	test.each([
		{ surface: "the library", path: "/tracks", live: true },
		{
			surface: "a playlist before live data loads",
			path: "/playlist/mix",
			live: false,
		},
	])("both players show the display cover from $surface", async ({
		path,
		live,
	}) => {
		stubLibrary(
			live ? {} : { "GET /api/v1/tracks/fallback": () => failJson(500) },
		);
		await renderAt(path);

		await userEvent.click(
			await screen.findByRole("button", { name: "Play Borrowed" }),
		);
		const mini = await playerButton();
		expect(coverIn(mini)).toBe(FALLBACK);
		await userEvent.click(mini);
		expect(
			coverIn(await screen.findByRole("dialog", { name: "Now playing" })),
		).toBe(FALLBACK);
	});

	test("the player follows a move to another collection", async () => {
		let moved = false;
		const current = () =>
			moved
				? {
						...tracks[1],
						display_cover_url: "/media/other",
						collection: { id: show.id, name: show.name, type: "album" },
					}
				: tracks[1];
		const member = { ...tracks[1], position: 0, added_at: album.created_at };
		stubLibrary({
			"GET /api/v1/tracks/fallback": () => okJson(current()),
			"GET /api/v1/tracks?pageSize=50": () => okJson([current()]),
			"GET /api/v1/collections/show-1": () =>
				okJson({
					...show,
					type: "album",
					cover_url: "/media/other",
					tracks: moved ? [{ ...member, ...current() }] : [],
				}),
			"POST /api/v1/collections/show-1/tracks": () => {
				moved = true;
				return okJson({ ...member, ...current() }, undefined, 201);
			},
		});
		const router = await renderAt("/tracks");
		await userEvent.click(
			await screen.findByRole("button", { name: "Play Borrowed" }),
		);
		expect(coverIn(await playerButton())).toBe(FALLBACK);

		await router.navigate({
			to: "/collections/$collectionId",
			params: { collectionId: show.id },
		});
		await userEvent.click(
			await screen.findByRole("button", { name: "Add tracks" }),
		);
		await userEvent.click(
			await screen.findByRole("checkbox", { name: /Borrowed/ }),
		);
		await userEvent.click(screen.getByRole("button", { name: "Add 1 track" }));
		await userEvent.click(
			await screen.findByRole("button", { name: "Move here" }),
		);

		await waitFor(async () =>
			expect(coverIn(await playerButton())).toBe("/media/other"),
		);
	});
});

describe("editing a track cover", () => {
	async function openEditor(title: string) {
		const [desktop] = await screen.findAllByRole("button", {
			name: `Options for ${title}`,
		});
		await userEvent.click(desktop);
		await userEvent.click(
			await screen.findByRole("menuitem", { name: "Edit details" }),
		);
		return reopenCover();
	}

	async function reopenCover() {
		await userEvent.click(
			await screen.findByRole("button", { name: "Edit cover" }),
		);
		return screen.findByRole("dialog", { name: "Edit cover" });
	}

	test("does not offer a collection fallback as the track's cover", async () => {
		stubLibrary();
		await renderAt("/tracks");

		const dialog = await openEditor("Borrowed");
		expect(coverIn(dialog)).toBeNull();
		expect(
			within(dialog).queryByRole("button", { name: "Remove cover" }),
		).toBeNull();
		expect(
			within(dialog).getByText(/uses the cover of "Night Drive"/),
		).toBeTruthy();
	});

	test("falls back after removing the track's own cover", async () => {
		let removed = false;
		stubLibrary({
			"GET /api/v1/tracks": () =>
				okJson([track("own", "Covered", removed ? null : OWN)]),
			"DELETE /api/v1/tracks/own/cover": () => {
				removed = true;
				return { ok: true, status: 204 };
			},
		});
		await renderAt("/tracks");

		const dialog = await openEditor("Covered");
		expect(coverIn(dialog)).toBe(OWN);
		await userEvent.click(
			within(dialog).getByRole("button", { name: "Remove cover" }),
		);
		await userEvent.click(within(dialog).getByRole("button", { name: "Save" }));
		await waitFor(() =>
			expect(screen.queryByRole("dialog", { name: "Edit cover" })).toBeNull(),
		);
		expect(coverIn(document.querySelector("li"))).toBe(FALLBACK);

		const reopened = await reopenCover();
		expect(coverIn(reopened)).toBeNull();
		expect(
			within(reopened).queryByRole("button", { name: "Remove cover" }),
		).toBeNull();
	});
});
