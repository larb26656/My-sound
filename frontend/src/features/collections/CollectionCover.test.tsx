// @vitest-environment jsdom
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import type { CollectionTrack } from "#/lib/api/collections";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { album, cleanupRoute, renderAt, show, stubApi } from "./test-helpers";

// Cropping needs canvas support that jsdom lacks.
vi.mock("#/components/ImagePicker", () => ({
	ImagePicker: ({ onChange }: { onChange: (file: File) => void }) => (
		<button
			type="button"
			onClick={() =>
				onChange(new File(["image"], "image.webp", { type: "image/webp" }))
			}
		>
			Choose image
		</button>
	),
}));

const DETAIL = "/api/v1/collections/album-1";
const OLD = "/media/old";
const NEW = "/media/new";

function member(cover: string | null): CollectionTrack {
	return {
		id: "one",
		title: "Opening",
		artist: "Artist",
		cover_url: null,
		display_cover_url: cover,
		duration_seconds: 120,
		state: "ready",
		position: 0,
		added_at: "2026-01-03T00:00:00Z",
	};
}

/** A stateful fake of an album whose only Track has no cover of its own. */
function stubCovers(initial: string | null = null) {
	const state = {
		cover: initial,
		exists: true,
		isMember: true,
		override: undefined as (() => unknown) | undefined,
	};
	const summary = () => {
		const { tracks: _, ...rest } = album;
		return { ...rest, cover_url: state.cover };
	};
	const mutate = (change: () => void, response: () => unknown) => () => {
		const overridden = state.override?.();
		if (overridden) return overridden;
		change();
		return response();
	};
	const noContent = () => ({ ok: true, status: 204 });
	const track = () => ({
		id: "one",
		title: "Opening",
		artist: "Artist",
		state: "ready",
		cover_url: null,
		display_cover_url: state.exists && state.isMember ? state.cover : null,
		collection:
			state.exists && state.isMember
				? { id: album.id, name: album.name, type: album.type }
				: null,
	});
	stubApi({
		"GET /api/v1/collections": () =>
			okJson(state.exists ? [summary(), show] : [show]),
		[`GET ${DETAIL}`]: () =>
			okJson({
				...summary(),
				tracks: state.isMember ? [member(state.cover)] : [],
			}),
		[`POST ${DETAIL}/cover/uploads`]: () =>
			okJson({ file_id: "new", upload_url: "/media/put" }, undefined, 201),
		"PUT /media/put": () => ({ ok: true, status: 201 }),
		[`POST ${DETAIL}/cover/uploads/new/confirm`]: mutate(
			() => {
				state.cover = NEW;
			},
			() => okJson(summary()),
		),
		[`DELETE ${DETAIL}/cover`]: mutate(() => {
			state.cover = null;
		}, noContent),
		[`DELETE ${DETAIL}`]: mutate(() => {
			state.exists = false;
		}, noContent),
		[`DELETE ${DETAIL}/tracks/one`]: mutate(() => {
			state.isMember = false;
		}, noContent),
		"GET /api/v1/tracks/one": () => okJson(track()),
		"GET /api/v1/tracks/one/audio": () => okJson({ url: "/media/audio" }),
	});
	return state;
}

const coverIn = (element: Element | null | undefined) =>
	element?.querySelector("img")?.getAttribute("src") ?? null;

async function headerCover() {
	const heading = await screen.findByRole("heading", { name: album.name });
	return coverIn(heading.closest("header"));
}
const rowCover = () => coverIn(screen.getByRole("listitem"));
const playerCover = () =>
	coverIn(screen.getByRole("button", { name: "Open player for Opening" }));

async function openDialog(name = "Edit cover") {
	await userEvent.click(await screen.findByRole("button", { name }));
	return within(await screen.findByRole("dialog"));
}

async function play() {
	await userEvent.click(
		await screen.findByRole("button", { name: "Play Opening" }),
	);
	return screen.findByLabelText("Audio player for Opening");
}

beforeEach(() => {
	vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue();
	URL.createObjectURL = () => "blob:preview";
	URL.revokeObjectURL = () => undefined;
});
afterEach(cleanupRoute);

describe("showing a collection cover", () => {
	test("shows covers in the list and keeps the placeholder otherwise", async () => {
		stubCovers(OLD);
		await renderAt("/collections");

		const covered = await screen.findByRole("link", { name: /Night Drive/ });
		expect(coverIn(covered)).toBe(OLD);
		const plain = screen.getByRole("link", { name: /Weekly Talk/ });
		expect(coverIn(plain)).toBeNull();
		expect(plain.querySelector("svg")).toBeTruthy();

		fireEvent.error(covered.querySelector("img") as HTMLImageElement);
		expect(coverIn(covered)).toBeNull();
		expect(covered.querySelector("svg")).toBeTruthy();
	});
});

describe("changing a collection cover", () => {
	test.each([
		{ action: "uploads", initial: null },
		{ action: "replaces", initial: OLD },
	])("$action the cover and refreshes tracks that use it", async ({
		initial,
	}) => {
		stubCovers(initial);
		await renderAt("/collections/album-1");
		expect(await headerCover()).toBe(initial);

		const dialog = await openDialog();
		expect(coverIn(screen.getByRole("dialog"))).toBe(initial);
		await userEvent.click(dialog.getByRole("button", { name: "Choose image" }));
		await userEvent.click(dialog.getByRole("button", { name: "Save" }));

		expect(await screen.findByText("Album cover updated.")).toBeTruthy();
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		expect(await headerCover()).toBe(NEW);
		expect(rowCover()).toBe(NEW);
	});

	test("removes the cover", async () => {
		stubCovers(OLD);
		await renderAt("/collections/album-1");

		const dialog = await openDialog();
		await userEvent.click(dialog.getByRole("button", { name: "Remove cover" }));
		await userEvent.click(dialog.getByRole("button", { name: "Save" }));

		expect(await screen.findByText("Album cover removed.")).toBeTruthy();
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		expect(await headerCover()).toBeNull();
		expect(rowCover()).toBeNull();
	});

	test("keeps the cover when cancelled", async () => {
		const state = stubCovers(OLD);
		await renderAt("/collections/album-1");

		const dialog = await openDialog();
		await userEvent.click(dialog.getByRole("button", { name: "Remove cover" }));
		await userEvent.click(dialog.getByRole("button", { name: "Cancel" }));

		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		expect(state.cover).toBe(OLD);
		expect(screen.queryByText(/cover removed/)).toBeNull();
	});

	test("disables saving while the cover is being saved", async () => {
		stubCovers().override = () => new Promise(() => undefined);
		await renderAt("/collections/album-1");

		const dialog = await openDialog();
		await userEvent.click(dialog.getByRole("button", { name: "Choose image" }));
		await userEvent.click(dialog.getByRole("button", { name: "Save" }));

		const saving = await dialog.findByRole("button", { name: "Saving..." });
		expect((saving as HTMLButtonElement).disabled).toBe(true);
	});

	test("shows the error and allows a retry when saving fails", async () => {
		const state = stubCovers(OLD);
		state.override = () =>
			failJson(400, { code: "VALIDATION", message: "Invalid image" });
		await renderAt("/collections/album-1");

		const dialog = await openDialog();
		await userEvent.click(dialog.getByRole("button", { name: "Choose image" }));
		await userEvent.click(dialog.getByRole("button", { name: "Save" }));
		expect((await dialog.findByRole("alert")).textContent).toBe(
			"Invalid image",
		);
		expect(screen.queryByText("Album cover updated.")).toBeNull();

		state.override = undefined;
		await userEvent.click(dialog.getByRole("button", { name: "Save" }));
		expect(await screen.findByText("Album cover updated.")).toBeTruthy();
	});
});

describe("the playing track's cover", () => {
	test.each([
		{
			change: "replacing the collection cover",
			open: "Edit cover",
			steps: ["Choose image", "Save"],
			expected: NEW,
		},
		{
			change: "removing the collection cover",
			open: "Edit cover",
			steps: ["Remove cover", "Save"],
			expected: null,
		},
		{
			change: "removing the track from the collection",
			open: "Remove Opening",
			steps: ["Remove track"],
			expected: null,
		},
		{
			change: "deleting the collection",
			open: "Delete album",
			steps: ["Delete album"],
			expected: null,
		},
	])("updates without restarting audio after $change", async ({
		open,
		steps,
		expected,
	}) => {
		stubCovers(OLD);
		await renderAt("/collections/album-1");
		const audio = await play();
		expect(playerCover()).toBe(OLD);
		await waitFor(() => expect(audio.getAttribute("src")).toBe("/media/audio"));
		const plays = vi.mocked(HTMLMediaElement.prototype.play).mock.calls.length;

		const dialog = await openDialog(open);
		for (const name of steps) {
			await userEvent.click(dialog.getByRole("button", { name }));
		}

		await waitFor(() => expect(playerCover()).toBe(expected));
		expect(screen.getByLabelText("Audio player for Opening")).toBe(audio);
		expect(HTMLMediaElement.prototype.play).toHaveBeenCalledTimes(plays);
	});
});

describe("creating a collection with a cover", () => {
	function stubCreation() {
		const state = {
			created: 0,
			edits: [] as unknown[],
			cover: null as string | null,
			name: album.name,
			fail: false,
		};
		const summary = () => ({
			...album,
			name: state.name,
			cover_url: state.cover,
		});
		stubApi({
			"GET /api/v1/collections": () => okJson(state.created ? [summary()] : []),
			"POST /api/v1/collections": () => {
				state.created += 1;
				return okJson(summary(), undefined, 201);
			},
			[`PATCH ${DETAIL}`]: (body) => {
				state.edits.push(body);
				state.name = (body as { name: string }).name;
				return okJson(summary());
			},
			[`POST ${DETAIL}/cover/uploads`]: () =>
				okJson({ file_id: "new", upload_url: "/media/put" }, undefined, 201),
			"PUT /media/put": () => ({ ok: true, status: 201 }),
			[`POST ${DETAIL}/cover/uploads/new/confirm`]: () => {
				if (state.fail)
					return failJson(400, {
						code: "VALIDATION",
						message: "Invalid image",
					});
				state.cover = NEW;
				return okJson(summary());
			},
		});
		return state;
	}

	async function fill() {
		await renderAt("/collections");
		const dialog = await openDialog("Create collection");
		await userEvent.type(dialog.getByLabelText("Album name"), album.name);
		await userEvent.click(dialog.getByRole("button", { name: "Choose image" }));
		await userEvent.click(dialog.getByRole("button", { name: "Create album" }));
		return dialog;
	}

	test("uploads the chosen cover", async () => {
		stubCreation();
		await fill();

		expect(
			await screen.findByText('Album "Night Drive" created.'),
		).toBeTruthy();
		expect(coverIn(screen.getByRole("link", { name: /Night Drive/ }))).toBe(
			NEW,
		);
	});

	test("retries a failed upload without creating a duplicate", async () => {
		const state = stubCreation();
		state.fail = true;
		const dialog = await fill();

		expect((await dialog.findByRole("alert")).textContent).toBe(
			'Album "Night Drive" was created, but its cover could not be uploaded: Invalid image',
		);
		state.fail = false;
		await userEvent.type(dialog.getByLabelText("Album name"), " II");
		await userEvent.click(dialog.getByRole("button", { name: "Try again" }));

		expect(
			await screen.findByText('Album "Night Drive II" created.'),
		).toBeTruthy();
		expect(state.created).toBe(1);
		expect(state.edits).toEqual([
			{ name: "Night Drive II", description: null, type: "album" },
		]);
		expect(coverIn(screen.getByRole("link", { name: /Night Drive II/ }))).toBe(
			NEW,
		);
	});
});
