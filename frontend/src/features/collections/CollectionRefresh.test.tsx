// @vitest-environment jsdom
import { focusManager } from "@tanstack/react-query";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test } from "vitest";
import type { CollectionTrack } from "#/lib/api/collections";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { album, cleanupRoute, renderAt, show, stubApi } from "./test-helpers";

afterEach(() => {
	focusManager.setFocused(undefined);
	cleanupRoute();
});

function episode(id: string, title: string, position = 0): CollectionTrack {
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

const failure = () => failJson(500, { code: "INTERNAL_SERVER_ERROR" });

function refocus() {
	focusManager.setFocused(false);
	focusManager.setFocused(true);
}

async function retry() {
	await userEvent.click(screen.getByRole("button", { name: "Try again" }));
	await waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
}

describe("failed refresh", () => {
	test.each([
		{ name: "a filled list", initial: [album], shown: "Night Drive" },
		{ name: "an empty list", initial: [], shown: "No collections yet" },
	])("warns above $name of collections until a retry succeeds", async ({
		initial,
		shown,
	}) => {
		let response: unknown = okJson(initial);
		stubApi({ "GET /api/v1/collections": () => response });
		await renderAt("/collections");
		await screen.findByText(shown);

		response = failure();
		refocus();
		expect((await screen.findByRole("alert")).textContent).toContain(
			"Could not refresh collections.",
		);
		expect(screen.getByText(shown)).toBeTruthy();

		response = okJson([show]);
		await retry();
		expect(screen.getByText("Weekly Talk")).toBeTruthy();
	});

	test("warns on the collection page until a retry succeeds", async () => {
		let response: unknown = okJson(album);
		stubApi({ "GET /api/v1/collections/album-1": () => response });
		await renderAt("/collections/album-1");
		await screen.findByRole("heading", { name: "Night Drive" });

		response = failure();
		refocus();
		expect((await screen.findByRole("alert")).textContent).toContain(
			"Could not refresh this album.",
		);
		expect(screen.getByRole("heading", { name: "Night Drive" })).toBeTruthy();

		response = okJson({ ...album, name: "Morning Drive" });
		await retry();
		expect(screen.getByRole("heading", { name: "Morning Drive" })).toBeTruthy();
	});

	test.each([
		{ failing: "the sorted view", failManual: false, message: "episodes" },
		{ failing: "both views", failManual: true, message: "this show" },
	])("warns once for $failing after adding an episode", async ({
		failManual,
		message,
	}) => {
		const pilot = episode("one", "Pilot");
		const second = episode("two", "Second", 1);
		let members = [pilot];
		let fail = false;
		const load = (failing: boolean) => () =>
			fail && failing ? failure() : okJson({ ...show, tracks: members });
		stubApi({
			"GET /api/v1/collections/show-1": load(failManual),
			"GET /api/v1/collections/show-1?addedAtSort=desc": load(true),
			"GET /api/v1/tracks?pageSize=50": () =>
				okJson([
					{ id: "two", title: "Second", artist: "Artist", state: "ready" },
				]),
			"POST /api/v1/collections/show-1/tracks": () => {
				members = [pilot, second];
				fail = true;
				return okJson(second, undefined, 201);
			},
		});
		await renderAt("/collections/show-1");
		await screen.findByRole("button", { name: "Play Pilot" });

		await userEvent.click(screen.getByRole("button", { name: "Add episodes" }));
		const dialog = within(await screen.findByRole("dialog"));
		await userEvent.click(
			await dialog.findByRole("checkbox", { name: /Second/ }),
		);
		await userEvent.click(
			dialog.getByRole("button", { name: "Add 1 episode" }),
		);

		await screen.findByText('Added 1 episode to "Weekly Talk".');
		expect((await screen.findByRole("alert")).textContent).toContain(
			`Could not refresh ${message}.`,
		);
		expect(screen.getByRole("button", { name: "Play Pilot" })).toBeTruthy();

		fail = false;
		await retry();
		expect(screen.getByRole("button", { name: "Play Second" })).toBeTruthy();
	});
});
