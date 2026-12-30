// @vitest-environment jsdom
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test } from "vitest";
import type {
	CollectionDetail,
	EditCollectionInput,
} from "#/lib/api/collections";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { album, cleanupRoute, renderAt, show, stubApi } from "./test-helpers";

const withTrack: CollectionDetail = {
	...album,
	tracks: [
		{
			id: "one",
			title: "Opening",
			artist: "Artist",
			cover_url: null,
			display_cover_url: null,
			duration_seconds: 120,
			state: "ready",
			position: 0,
			added_at: "2026-01-03T00:00:00Z",
		},
	],
};

/** A stateful fake of the album's endpoints. */
function stubCollection(initial: CollectionDetail = album) {
	const state = {
		collection: initial as CollectionDetail | undefined,
		edits: [] as unknown[],
		deletes: 0,
		/** Overrides the next mutation responses when it returns a value. */
		override: undefined as (() => unknown) | undefined,
	};
	stubApi({
		"GET /api/v1/collections": () =>
			okJson(state.collection ? [show, state.collection] : [show]),
		"GET /api/v1/collections/album-1": () =>
			state.collection
				? okJson(state.collection)
				: failJson(404, { code: "NOT_FOUND" }),
		"PATCH /api/v1/collections/album-1": (raw) => {
			const body = raw as EditCollectionInput;
			state.edits.push(body);
			const overridden = state.override?.();
			if (overridden) return overridden;
			state.collection = { ...initial, ...state.collection, ...body };
			const { tracks: _, ...summary } = state.collection;
			return okJson(summary);
		},
		"DELETE /api/v1/collections/album-1": () => {
			state.deletes += 1;
			const overridden = state.override?.();
			if (overridden) return overridden;
			state.collection = undefined;
			return { ok: true, status: 204 };
		},
	});
	return state;
}

async function openDialog(name: string) {
	await userEvent.click(await screen.findByRole("button", { name }));
	return within(await screen.findByRole("dialog"));
}

const pending = () => new Promise(() => undefined);
const failure = () => failJson(500, { message: "Something broke" });

afterEach(cleanupRoute);

describe("editing a collection", () => {
	test("saves the new details and adopts the new type's wording", async () => {
		const state = stubCollection(withTrack);
		await renderAt("/collections/album-1");

		const dialog = await openDialog("Edit album");
		const name = dialog.getByLabelText("Album name") as HTMLInputElement;
		expect(name.value).toBe("Night Drive");
		await userEvent.click(dialog.getByRole("radio", { name: "Show" }));
		await userEvent.clear(name);
		await userEvent.type(name, "Night Talk");
		const description = dialog.getByLabelText(
			"Show description (optional)",
		) as HTMLTextAreaElement;
		expect(description.value).toBe("Songs for late evenings");
		await userEvent.clear(description);
		await userEvent.type(description, "Late interviews");
		await userEvent.click(dialog.getByRole("button", { name: "Save changes" }));

		expect(await screen.findByText('Show "Night Talk" updated.')).toBeTruthy();
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		expect(screen.getByRole("heading", { name: "Night Talk" })).toBeTruthy();
		const about = screen.getByRole("region", { name: "About this show" });
		expect(within(about).getByText("Late interviews")).toBeTruthy();
		const episodes = screen.getByRole("region", { name: "Episodes" });
		expect(within(episodes).getByText("Opening")).toBeTruthy();
		expect(screen.getByRole("button", { name: "Edit show" })).toBeTruthy();
		expect(state.edits).toEqual([
			{ name: "Night Talk", description: "Late interviews", type: "show" },
		]);
	});

	test("clears an emptied description", async () => {
		const state = stubCollection();
		await renderAt("/collections/album-1");

		const dialog = await openDialog("Edit album");
		await userEvent.clear(
			dialog.getByLabelText("Album description (optional)"),
		);
		await userEvent.click(dialog.getByRole("button", { name: "Save changes" }));

		expect(
			await screen.findByText("This album has no description yet."),
		).toBeTruthy();
		expect(state.edits).toEqual([
			{ name: "Night Drive", description: null, type: "album" },
		]);
	});

	test("requires a name before saving", async () => {
		const state = stubCollection();
		await renderAt("/collections/album-1");

		const dialog = await openDialog("Edit album");
		await userEvent.clear(dialog.getByLabelText("Album name"));
		await userEvent.click(dialog.getByRole("button", { name: "Save changes" }));

		expect(await dialog.findByText("Please enter an album name")).toBeTruthy();
		expect(state.edits).toEqual([]);
	});

	test("discards changes when cancelled", async () => {
		const state = stubCollection();
		await renderAt("/collections/album-1");

		const dialog = await openDialog("Edit album");
		await userEvent.type(dialog.getByLabelText("Album name"), " II");
		await userEvent.click(dialog.getByRole("button", { name: "Cancel" }));
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());

		const reopened = await openDialog("Edit album");
		expect(
			(reopened.getByLabelText("Album name") as HTMLInputElement).value,
		).toBe("Night Drive");
		expect(state.edits).toEqual([]);
	});

	test("disables saving while it is in progress", async () => {
		stubCollection().override = pending;
		await renderAt("/collections/album-1");

		const dialog = await openDialog("Edit album");
		await userEvent.click(dialog.getByRole("button", { name: "Save changes" }));

		const saving = await dialog.findByRole("button", { name: "Saving..." });
		expect((saving as HTMLButtonElement).disabled).toBe(true);
	});

	test("keeps the changes and allows a retry when saving fails", async () => {
		const state = stubCollection();
		state.override = failure;
		await renderAt("/collections/album-1");

		const dialog = await openDialog("Edit album");
		const name = dialog.getByLabelText("Album name") as HTMLInputElement;
		await userEvent.type(name, " II");
		await userEvent.click(dialog.getByRole("button", { name: "Save changes" }));
		expect((await dialog.findByRole("alert")).textContent).toBe(
			"Something broke",
		);
		expect(name.value).toBe("Night Drive II");

		state.override = undefined;
		await userEvent.click(dialog.getByRole("button", { name: "Save changes" }));
		expect(
			await screen.findByText('Album "Night Drive II" updated.'),
		).toBeTruthy();
	});
});

describe("deleting a collection", () => {
	test("deletes after confirmation and returns to the list", async () => {
		const state = stubCollection(withTrack);
		const router = await renderAt("/collections");
		await userEvent.click(
			await screen.findByRole("link", { name: /Night Drive/ }),
		);

		const dialog = await openDialog("Delete album");
		expect(
			dialog.getByText(/Its tracks stay in your library and in any playlists/),
		).toBeTruthy();
		expect(state.deletes).toBe(0);
		await userEvent.click(dialog.getByRole("button", { name: "Delete album" }));

		expect(
			await screen.findByText('Album "Night Drive" deleted.'),
		).toBeTruthy();
		expect(router.state.location.pathname).toBe("/collections");
		expect(
			await screen.findByRole("link", { name: /Weekly Talk/ }),
		).toBeTruthy();
		expect(screen.queryByRole("link", { name: /Night Drive/ })).toBeNull();
		expect(state.deletes).toBe(1);
	});

	test("does not repeat the confirmation on a later visit", async () => {
		stubCollection();
		const router = await renderAt("/collections/album-1");
		const dialog = await openDialog("Delete album");
		await userEvent.click(dialog.getByRole("button", { name: "Delete album" }));
		await screen.findByText('Album "Night Drive" deleted.');

		await router.navigate({
			to: "/collections/$collectionId",
			params: { collectionId: "album-1" },
		});
		await screen.findByText("Collection not found");
		router.history.back();

		expect(
			await screen.findByRole("link", { name: /Weekly Talk/ }),
		).toBeTruthy();
		expect(screen.queryByText('Album "Night Drive" deleted.')).toBeNull();
	});

	test("keeps the collection when cancelled", async () => {
		const state = stubCollection();
		await renderAt("/collections/album-1");

		const dialog = await openDialog("Delete album");
		await userEvent.click(dialog.getByRole("button", { name: "Cancel" }));

		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		expect(screen.getByRole("heading", { name: "Night Drive" })).toBeTruthy();
		expect(state.deletes).toBe(0);
	});

	test("disables deletion while it is in progress", async () => {
		stubCollection().override = pending;
		await renderAt("/collections/album-1");

		const dialog = await openDialog("Delete album");
		await userEvent.click(dialog.getByRole("button", { name: "Delete album" }));

		const deleting = await dialog.findByRole("button", {
			name: "Deleting...",
		});
		expect((deleting as HTMLButtonElement).disabled).toBe(true);
	});

	test("shows the error and allows a retry when deletion fails", async () => {
		const state = stubCollection();
		state.override = failure;
		const router = await renderAt("/collections/album-1");

		const dialog = await openDialog("Delete album");
		await userEvent.click(dialog.getByRole("button", { name: "Delete album" }));
		expect((await dialog.findByRole("alert")).textContent).toBe(
			"Something broke",
		);
		expect(router.state.location.pathname).toBe("/collections/album-1");

		state.override = undefined;
		await userEvent.click(dialog.getByRole("button", { name: "Delete album" }));
		expect(
			await screen.findByText('Album "Night Drive" deleted.'),
		).toBeTruthy();
	});
});
