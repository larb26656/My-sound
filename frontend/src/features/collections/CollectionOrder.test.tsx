// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test } from "vitest";
import type { CollectionDetail, CollectionTrack } from "#/lib/api/collections";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { formatDate } from "#/lib/date";
import { CollectionTracks } from "./CollectionTracks";
import { album, cleanupRoute, renderAt, show, stubApi } from "./test-helpers";

function member(
	id: string,
	title: string,
	duration: number,
	day: number,
): CollectionTrack {
	return {
		id,
		title,
		artist: "Artist",
		cover_url: null,
		display_cover_url: null,
		duration_seconds: duration,
		state: "ready",
		position: 0,
		added_at: `2026-01-0${day}T12:00:00Z`,
	};
}

const bravo = member("b", "Bravo", 60, 2);
const alpha = member("a", "Alpha", 300, 3);
const charlie = member("c", "Charlie", 180, 1);

const comparators: Record<
	string,
	(a: CollectionTrack, b: CollectionTrack) => number
> = {
	titleSort: (a, b) => a.title.localeCompare(b.title),
	addedAtSort: (a, b) => a.added_at.localeCompare(b.added_at),
	durationSort: (a, b) => a.duration_seconds - b.duration_seconds,
};

/** A stateful fake of one Collection's detail, sort and order endpoints. */
function stubCollection(collection: CollectionDetail) {
	const base = `/api/v1/collections/${collection.id}`;
	const state = {
		collection,
		members: [bravo, charlie, alpha],
		orders: [] as string[][],
		sortOverride: undefined as (() => unknown) | undefined,
		orderOverride: undefined as (() => unknown) | undefined,
	};
	const detail = (tracks: CollectionTrack[]) =>
		okJson({ ...state.collection, tracks });
	const handlers: Record<string, (body: unknown) => unknown> = {
		"GET /api/v1/collections": () => okJson([state.collection]),
		[`GET ${base}`]: () => detail(state.members),
		[`PUT ${base}/track-order`]: async (body) => {
			const { track_ids } = body as { track_ids: string[] };
			state.orders.push(track_ids);
			const override = await state.orderOverride?.();
			if (override) return override;
			state.members = track_ids.flatMap((id) =>
				state.members.filter((track) => track.id === id),
			);
			return detail(state.members);
		},
	};
	for (const [field, compare] of Object.entries(comparators)) {
		for (const direction of ["asc", "desc"]) {
			handlers[`GET ${base}?${field}=${direction}`] = () =>
				state.sortOverride?.() ??
				detail(
					[...state.members].sort(
						(a, b) => (direction === "asc" ? 1 : -1) * compare(a, b),
					),
				);
		}
	}
	stubApi(handlers);
	return state;
}

function listed() {
	return screen
		.queryAllByRole("listitem")
		.map((row) => row.querySelector("p")?.textContent);
}

async function expectListed(...titles: string[]) {
	await waitFor(() => expect(listed()).toEqual(titles));
}

async function chooseSort(label: string) {
	await userEvent.click(
		await screen.findByRole("combobox", { name: /Sort by/ }),
	);
	await userEvent.click(await screen.findByRole("option", { name: label }));
}

afterEach(cleanupRoute);

describe("sorting collection tracks", () => {
	test("opens an album in manual order", async () => {
		stubCollection(album);
		await renderAt("/collections/album-1");

		await expectListed("Bravo", "Charlie", "Alpha");
		expect(
			screen.getByRole("combobox", { name: /Sort by/ }).textContent,
		).toContain("Manual order");
	});

	test("opens a show with the most recently added episodes first", async () => {
		stubCollection(show);
		await renderAt("/collections/show-1");

		await expectListed("Alpha", "Bravo", "Charlie");
		expect(
			screen.getByRole("combobox", { name: /Sort by/ }).textContent,
		).toContain("Date added");
	});

	test.each([
		{
			label: "Title",
			first: ["Alpha", "Bravo", "Charlie"],
			reverse: "A to Z, reverse sort direction",
		},
		{
			label: "Date added",
			first: ["Alpha", "Bravo", "Charlie"],
			reverse: "Newest first, reverse sort direction",
		},
		{
			label: "Duration",
			first: ["Bravo", "Charlie", "Alpha"],
			reverse: "Shortest first, reverse sort direction",
		},
	])("sorts by $label in both directions", async ({
		label,
		first,
		reverse,
	}) => {
		stubCollection(album);
		await renderAt("/collections/album-1");

		await chooseSort(label);
		await expectListed(...first);
		await userEvent.click(screen.getByRole("button", { name: reverse }));
		await expectListed(...[...first].reverse());
	});

	test("shows the value tracks are sorted by", async () => {
		stubCollection(album);
		await renderAt("/collections/album-1");

		await chooseSort("Duration");
		expect(await screen.findByText("Artist · 5:00")).toBeTruthy();
		await chooseSort("Date added");
		expect(
			await screen.findByText(`Artist · Added ${formatDate(alpha.added_at)}`),
		).toBeTruthy();
	});

	test("keeps the manual order after sorting", async () => {
		const state = stubCollection(album);
		await renderAt("/collections/album-1");

		await chooseSort("Title");
		await expectListed("Alpha", "Bravo", "Charlie");
		await chooseSort("Manual order");
		await expectListed("Bravo", "Charlie", "Alpha");
		expect(state.orders).toEqual([]);
	});

	test("restores the default sort when the page is reopened", async () => {
		stubCollection(show);
		const router = await renderAt("/collections/show-1");
		await chooseSort("Title");
		await screen.findByText(/Sorted by title, A to Z/);

		await router.navigate({ to: "/collections" });
		await userEvent.click(
			await screen.findByRole("link", { name: /Weekly Talk/ }),
		);
		expect(
			await screen.findByText(/Sorted by date added, newest first/),
		).toBeTruthy();
	});

	test("applies a changed type's default on the next opening", async () => {
		const state = stubCollection(album);
		const client = new QueryClient();
		const view = (collection: CollectionDetail) => (
			<QueryClientProvider client={client}>
				<CollectionTracks
					collection={{ ...collection, tracks: state.members }}
				/>
			</QueryClientProvider>
		);
		const opened = render(view(album));
		state.collection = { ...album, type: "show" };

		opened.rerender(view(state.collection));
		expect(screen.getByText("Showing manual order.")).toBeTruthy();

		opened.unmount();
		render(view(state.collection));
		await expectListed("Alpha", "Bravo", "Charlie");
	});

	test("shows a loading state while sorting", async () => {
		const state = stubCollection(album);
		state.sortOverride = () => new Promise(() => undefined);
		await renderAt("/collections/album-1");

		await chooseSort("Title");
		expect(await screen.findByText("Sorting tracks...")).toBeTruthy();
		expect(listed()).toEqual([]);
	});

	test("recovers after retrying a failed sort", async () => {
		const state = stubCollection(show);
		state.sortOverride = () => failJson(500, { message: "Something broke" });
		await renderAt("/collections/show-1");

		expect((await screen.findByRole("alert")).textContent).toContain(
			"Could not sort episodes. Something broke",
		);
		state.sortOverride = undefined;
		await userEvent.click(screen.getByRole("button", { name: "Try again" }));
		await expectListed("Alpha", "Bravo", "Charlie");
	});
});

function isDisabled(name: string) {
	return (
		screen.getByRole("button", { name }).getAttribute("aria-disabled") ===
		"true"
	);
}

async function startReordering() {
	await renderAt("/collections/album-1");
	await userEvent.click(await screen.findByRole("button", { name: "Reorder" }));
}

describe("reordering collection tracks", () => {
	test("moves a track and confirms the saved order", async () => {
		const state = stubCollection(album);
		await startReordering();

		await userEvent.click(
			screen.getByRole("button", { name: "Move Charlie up" }),
		);
		expect(
			await screen.findByText('Moved "Charlie" to position 1. Order saved.'),
		).toBeTruthy();
		await expectListed("Charlie", "Bravo", "Alpha");

		await userEvent.click(
			screen.getByRole("button", { name: "Move Bravo down" }),
		);
		await expectListed("Charlie", "Alpha", "Bravo");
		expect(state.orders).toEqual([
			["c", "b", "a"],
			["c", "a", "b"],
		]);

		await userEvent.click(screen.getByRole("button", { name: "Done" }));
		expect(screen.getByRole("button", { name: "Play Charlie" })).toBeTruthy();
	});

	test("disables moves past either end", async () => {
		stubCollection(album);
		await startReordering();

		expect(isDisabled("Move Bravo up")).toBe(true);
		expect(isDisabled("Move Alpha down")).toBe(true);
		expect(isDisabled("Move Charlie up")).toBe(false);
	});

	test("keeps keyboard focus on the moved track", async () => {
		stubCollection(album);
		await startReordering();

		screen.getByRole("button", { name: "Move Alpha up" }).focus();
		await userEvent.keyboard("{Enter}");
		await expectListed("Bravo", "Alpha", "Charlie");
		await waitFor(() =>
			expect(document.activeElement?.getAttribute("aria-label")).toBe(
				"Move Alpha up",
			),
		);

		await userEvent.keyboard("{Enter}");
		await expectListed("Alpha", "Bravo", "Charlie");
		await waitFor(() =>
			expect(document.activeElement?.getAttribute("aria-label")).toBe(
				"Move Alpha down",
			),
		);
	});

	test("shows a saving state and blocks further moves", async () => {
		const state = stubCollection(album);
		state.orderOverride = () => new Promise(() => undefined);
		await startReordering();

		await userEvent.click(
			screen.getByRole("button", { name: "Move Charlie up" }),
		);
		expect(await screen.findByText("Saving order...")).toBeTruthy();
		expect(isDisabled("Move Charlie down")).toBe(true);
		await userEvent.click(
			screen.getByRole("button", { name: "Move Charlie down" }),
		);
		expect(state.orders).toHaveLength(1);
	});

	test("keeps the previous order when saving fails and allows a retry", async () => {
		const state = stubCollection(album);
		state.orderOverride = () => failJson(500, { message: "Something broke" });
		await startReordering();

		await userEvent.click(
			screen.getByRole("button", { name: "Move Charlie up" }),
		);
		expect((await screen.findByRole("alert")).textContent).toBe(
			"Could not save the order. Something broke",
		);
		expect(listed()).toEqual(["Bravo", "Charlie", "Alpha"]);

		state.orderOverride = undefined;
		await userEvent.click(
			screen.getByRole("button", { name: "Move Charlie up" }),
		);
		await expectListed("Charlie", "Bravo", "Alpha");
		expect(screen.queryByRole("alert")).toBeNull();
	});

	test("refreshes the list when membership changed elsewhere", async () => {
		const state = stubCollection(album);
		await startReordering();
		state.members = [bravo, charlie];
		state.orderOverride = () => failJson(409, { code: "CONFLICT" });

		await userEvent.click(
			screen.getByRole("button", { name: "Move Charlie up" }),
		);
		expect((await screen.findByRole("alert")).textContent).toContain(
			"the tracks in this album changed",
		);
		expect(listed()).toEqual(["Bravo", "Charlie"]);
	});

	test("is offered only in a show's manual view", async () => {
		stubCollection(show);
		await renderAt("/collections/show-1");

		expect(
			await screen.findByText(/Switch to manual order to reorder episodes/),
		).toBeTruthy();
		expect(screen.queryByRole("button", { name: "Reorder" })).toBeNull();

		await chooseSort("Manual order");
		await expectListed("Bravo", "Charlie", "Alpha");
		await userEvent.click(screen.getByRole("button", { name: "Reorder" }));
		await userEvent.click(
			screen.getByRole("button", { name: "Move Charlie up" }),
		);
		await expectListed("Charlie", "Bravo", "Alpha");

		await chooseSort("Title");
		await expectListed("Alpha", "Bravo", "Charlie");
		expect(screen.queryByRole("button", { name: /^Move / })).toBeNull();
	});
});
