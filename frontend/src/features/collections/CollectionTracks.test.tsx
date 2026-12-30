// @vitest-environment jsdom
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test, vi } from "vitest";
import type { CollectionTrack } from "#/lib/api/collections";
import { failJson, okJson } from "#/lib/api/test-helpers";
import type { Track, TrackCollection } from "#/lib/api/tracks";
import { album, cleanupRoute, renderAt, show, stubApi } from "./test-helpers";

const DETAIL = "GET /api/v1/collections/album-1";
const ADD = "POST /api/v1/collections/album-1/tracks";
const LIBRARY = "GET /api/v1/tracks?pageSize=50";
const otherShow: TrackCollection = {
	id: show.id,
	name: show.name,
	type: show.type,
};

function libraryTrack(
	id: string,
	title: string,
	collection: TrackCollection | null = null,
): Track {
	return { id, title, artist: "Artist", state: "ready", collection };
}

/** A stateful fake of the album's membership endpoints. */
function stubLibrary(library: Track[], initial: CollectionTrack[] = []) {
	const state = {
		library,
		members: initial,
		requests: [] as unknown[],
		failAdd: undefined as ((body: { track_id: string }) => unknown) | undefined,
	};
	stubApi({
		[DETAIL]: () => okJson({ ...album, tracks: state.members }),
		[LIBRARY]: () => okJson(state.library),
		[ADD]: (raw) => {
			const body = raw as { track_id: string };
			state.requests.push(body);
			const failure = state.failAdd?.(body);
			if (failure) return failure;
			const source = state.library.find((t) => t.id === body.track_id);
			const added = member(
				body.track_id,
				source?.title ?? "",
				state.members.length,
			);
			state.members = [...state.members, added];
			return okJson(added, undefined, 201);
		},
	});
	return state;
}

async function openPicker() {
	await renderAt("/collections/album-1");
	await userEvent.click(
		await screen.findByRole("button", { name: "Add tracks" }),
	);
	return within(await screen.findByRole("dialog"));
}

async function pick(dialog: ReturnType<typeof within>, ...titles: string[]) {
	for (const title of titles) {
		await userEvent.click(
			await dialog.findByRole("checkbox", { name: new RegExp(title) }),
		);
	}
}

function member(id: string, title: string, position = 0): CollectionTrack {
	return {
		id,
		title,
		artist: "Artist",
		cover_url: null,
		display_cover_url: null,
		duration_seconds: 120,
		state: "ready",
		position,
		added_at: "2026-01-03T00:00:00Z",
	};
}

afterEach(cleanupRoute);

describe("collection tracks", () => {
	test("lists tracks in the order the API returns", async () => {
		stubApi({
			[DETAIL]: () =>
				okJson({
					...album,
					tracks: [member("b", "Zulu", 0), member("a", "Alpha", 1)],
				}),
		});
		await renderAt("/collections/album-1");

		const section = within(
			await screen.findByRole("region", { name: "Tracks" }),
		);
		const rows = section.getAllByRole("listitem");
		expect(rows.map((row) => row.textContent)).toEqual([
			"ZuluArtist",
			"AlphaArtist",
		]);
	});

	test("plays a track in the player", async () => {
		vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue();
		stubApi({
			[DETAIL]: () => okJson({ ...album, tracks: [member("one", "Song")] }),
			"GET /api/v1/tracks/one/audio": () =>
				okJson({ url: "https://example.com/song.mp3" }),
		});
		await renderAt("/collections/album-1");

		await userEvent.click(
			await screen.findByRole("button", { name: "Play Song" }),
		);
		const player = await screen.findByLabelText("Audio player for Song");
		expect(player.getAttribute("src")).toBe("https://example.com/song.mp3");
	});

	test.each([
		{ collection: album, heading: "Tracks", empty: "No tracks in this album" },
		{
			collection: show,
			heading: "Episodes",
			empty: "No episodes in this show",
		},
	])("explains an empty $collection.type", async ({
		collection,
		heading,
		empty,
	}) => {
		stubApi({
			[`GET /api/v1/collections/${collection.id}`]: () => okJson(collection),
		});
		await renderAt(`/collections/${collection.id}`);

		const section = await screen.findByRole("region", { name: heading });
		expect(within(section).getByText(empty)).toBeTruthy();
	});
});

describe("adding tracks to a collection", () => {
	test("adds selected tracks and confirms", async () => {
		const state = stubLibrary(
			[libraryTrack("one", "First"), libraryTrack("two", "Second")],
			[member("one", "First")],
		);
		const dialog = await openPicker();

		await pick(dialog, "Second");
		expect(dialog.queryByRole("checkbox", { name: /First/ })).toBeNull();
		await userEvent.click(dialog.getByRole("button", { name: "Add 1 track" }));

		expect(
			await screen.findByText('Added 1 track to "Night Drive".'),
		).toBeTruthy();
		expect(screen.getByRole("button", { name: "Play Second" })).toBeTruthy();
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		expect(state.requests).toEqual([{ track_id: "two" }]);
	});

	test("shows a loading state while the library loads", async () => {
		stubApi({
			[DETAIL]: () => okJson(album),
			[LIBRARY]: () => new Promise(() => undefined),
		});
		const dialog = await openPicker();
		expect(dialog.getByText("Loading tracks...")).toBeTruthy();
	});

	test("explains when no tracks can be added", async () => {
		stubLibrary([{ ...libraryTrack("one", "Draft"), state: "draft" }]);
		const dialog = await openPicker();
		expect(await dialog.findByText("No tracks available to add.")).toBeTruthy();
	});

	test("recovers after retrying a failed library load", async () => {
		let fail = true;
		stubApi({
			[DETAIL]: () => okJson(album),
			[LIBRARY]: () =>
				fail ? failJson(500) : okJson([libraryTrack("one", "First")]),
		});
		const dialog = await openPicker();

		expect(await dialog.findByText("Could not load tracks")).toBeTruthy();
		fail = false;
		await userEvent.click(dialog.getByRole("button", { name: "Try again" }));
		expect(await dialog.findByRole("checkbox", { name: /First/ })).toBeTruthy();
	});

	test("disables submission while adding", async () => {
		const state = stubLibrary([libraryTrack("one", "First")]);
		state.failAdd = () => new Promise(() => undefined);
		const dialog = await openPicker();

		await pick(dialog, "First");
		await userEvent.click(dialog.getByRole("button", { name: "Add 1 track" }));
		const pending = await dialog.findByRole("button", { name: "Adding..." });
		expect((pending as HTMLButtonElement).disabled).toBe(true);
	});

	test("retries only the remaining tracks after a partial failure", async () => {
		const state = stubLibrary([
			libraryTrack("one", "First"),
			libraryTrack("two", "Second"),
		]);
		state.failAdd = (body) =>
			body.track_id === "two"
				? failJson(500, { message: "Something broke" })
				: undefined;
		const dialog = await openPicker();

		await pick(dialog, "First", "Second");
		await userEvent.click(dialog.getByRole("button", { name: "Add 2 tracks" }));
		expect((await dialog.findByRole("alert")).textContent).toContain(
			"Something broke",
		);

		state.failAdd = undefined;
		await userEvent.click(dialog.getByRole("button", { name: "Add 1 track" }));
		expect(
			await screen.findByText('Added 2 tracks to "Night Drive".'),
		).toBeTruthy();
		expect(state.requests).toEqual([
			{ track_id: "one" },
			{ track_id: "two" },
			{ track_id: "two" },
		]);
	});
});

describe("moving a track from another collection", () => {
	async function startMove() {
		const state = stubLibrary([libraryTrack("one", "Pilot", otherShow)]);
		const dialog = await openPicker();
		expect(await dialog.findByText("In show: Weekly Talk")).toBeTruthy();
		await pick(dialog, "Pilot");
		await userEvent.click(dialog.getByRole("button", { name: "Add 1 track" }));
		return { state, dialog };
	}

	test("names the collection it will leave before moving", async () => {
		const { state, dialog } = await startMove();

		expect(
			await dialog.findByText('"Pilot" will leave the show "Weekly Talk".'),
		).toBeTruthy();
		expect(state.requests).toEqual([]);

		await userEvent.click(dialog.getByRole("button", { name: "Move here" }));
		expect(
			await screen.findByText('Added 1 track to "Night Drive".'),
		).toBeTruthy();
		expect(state.requests).toEqual([
			{ track_id: "one", move_from_collection_id: "show-1" },
		]);
	});

	test("returns to the selection without moving", async () => {
		const { state, dialog } = await startMove();

		await userEvent.click(await dialog.findByRole("button", { name: "Back" }));
		const box = dialog.getByRole("checkbox", { name: /Pilot/ });
		expect(box.getAttribute("aria-checked")).toBe("true");
		expect(state.requests).toEqual([]);
	});

	test("asks for confirmation when the track joined another collection meanwhile", async () => {
		const state = stubLibrary([libraryTrack("one", "Pilot")]);
		state.failAdd = () => {
			state.failAdd = undefined;
			state.library = [libraryTrack("one", "Pilot", otherShow)];
			return failJson(409, {
				code: "TRACK_IN_ANOTHER_COLLECTION",
				message: "Track belongs to another collection",
				detail: { collection: otherShow },
			});
		};
		const dialog = await openPicker();

		await pick(dialog, "Pilot");
		await userEvent.click(dialog.getByRole("button", { name: "Add 1 track" }));
		expect((await dialog.findByRole("alert")).textContent).toContain(
			"now in another collection",
		);

		await userEvent.click(dialog.getByRole("button", { name: "Add 1 track" }));
		expect(
			await dialog.findByText('"Pilot" will leave the show "Weekly Talk".'),
		).toBeTruthy();
		await userEvent.click(dialog.getByRole("button", { name: "Move here" }));
		await screen.findByText('Added 1 track to "Night Drive".');
		expect(state.requests[1]).toEqual({
			track_id: "one",
			move_from_collection_id: "show-1",
		});
	});
});

describe("removing a track from a collection", () => {
	const REMOVE = "DELETE /api/v1/collections/album-1/tracks/one";

	async function startRemoval(remove: () => unknown) {
		let members = [member("one", "Song")];
		const fetcher = stubApi({
			[DETAIL]: () => okJson({ ...album, tracks: members }),
			[REMOVE]: async () => {
				const response = (await remove()) as { ok: boolean };
				if (response.ok) members = [];
				return response;
			},
		});
		await renderAt("/collections/album-1");
		await userEvent.click(
			await screen.findByRole("button", { name: "Remove Song" }),
		);
		return { fetcher, dialog: within(await screen.findByRole("dialog")) };
	}

	test("removes the track after confirmation", async () => {
		const { dialog } = await startRemoval(() => ({ ok: true, status: 204 }));
		expect(dialog.getByText(/stays in your library/)).toBeTruthy();

		await userEvent.click(dialog.getByRole("button", { name: "Remove track" }));
		expect(
			await screen.findByText('Removed "Song" from "Night Drive".'),
		).toBeTruthy();
		expect(screen.getByText("No tracks in this album")).toBeTruthy();
	});

	test("keeps the track when cancelled", async () => {
		const { fetcher, dialog } = await startRemoval(() => failJson(500));
		await userEvent.click(dialog.getByRole("button", { name: "Cancel" }));
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		expect(screen.getByRole("button", { name: "Play Song" })).toBeTruthy();
		expect(fetcher).toHaveBeenCalledTimes(1);
	});

	test("disables removal while it is in progress", async () => {
		const { dialog } = await startRemoval(() => new Promise(() => undefined));
		await userEvent.click(dialog.getByRole("button", { name: "Remove track" }));
		const pending = await dialog.findByRole("button", { name: "Removing..." });
		expect((pending as HTMLButtonElement).disabled).toBe(true);
	});

	test("shows the error and allows a retry when removal fails", async () => {
		let fail = true;
		const { dialog } = await startRemoval(() =>
			fail
				? failJson(500, { message: "Something broke" })
				: { ok: true, status: 204 },
		);
		await userEvent.click(dialog.getByRole("button", { name: "Remove track" }));
		expect((await dialog.findByRole("alert")).textContent).toBe(
			"Something broke",
		);

		fail = false;
		await userEvent.click(dialog.getByRole("button", { name: "Remove track" }));
		expect(await screen.findByText("No tracks in this album")).toBeTruthy();
	});
});
