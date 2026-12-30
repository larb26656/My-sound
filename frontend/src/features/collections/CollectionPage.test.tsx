// @vitest-environment jsdom
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test } from "vitest";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { album, cleanupRoute, renderAt, show, stubApi } from "./test-helpers";

const DETAIL = "GET /api/v1/collections/album-1";

afterEach(cleanupRoute);

describe("collection detail", () => {
	test.each([
		{ collection: album, label: "Album", about: "About this album" },
		{ collection: show, label: "Show", about: "About this show" },
	])("shows the $label's name, description and type", async ({
		collection,
		label,
		about,
	}) => {
		stubApi({
			[`GET /api/v1/collections/${collection.id}`]: () => okJson(collection),
		});
		await renderAt(`/collections/${collection.id}`);

		expect(
			await screen.findByRole("heading", { name: collection.name }),
		).toBeTruthy();
		expect(screen.getByText(label)).toBeTruthy();
		const section = screen.getByRole("region", { name: about });
		expect(
			within(section).getByText(collection.description ?? ""),
		).toBeTruthy();
	});

	test("opens from the collections list", async () => {
		stubApi({
			"GET /api/v1/collections": () => okJson([album]),
			[DETAIL]: () => okJson(album),
		});
		const router = await renderAt("/collections");

		await userEvent.click(
			await screen.findByRole("link", { name: /Night Drive/ }),
		);
		expect(
			await screen.findByRole("region", { name: "About this album" }),
		).toBeTruthy();
		expect(router.state.location.pathname).toBe("/collections/album-1");
	});

	test("explains a missing description in the type's wording", async () => {
		stubApi({
			"GET /api/v1/collections/show-1": () =>
				okJson({ ...show, description: null }),
		});
		await renderAt("/collections/show-1");

		expect(
			await screen.findByText("This show has no description yet."),
		).toBeTruthy();
	});

	test("shows a loading state while the collection loads", async () => {
		stubApi({ [DETAIL]: () => new Promise(() => undefined) });
		await renderAt("/collections/album-1");

		expect(await screen.findByText("Loading collection...")).toBeTruthy();
	});

	test("reports a collection that does not exist", async () => {
		stubApi({ [DETAIL]: () => failJson(404, { code: "NOT_FOUND" }) });
		await renderAt("/collections/album-1");

		expect(await screen.findByText("Collection not found")).toBeTruthy();
		expect(screen.queryByRole("button", { name: "Try again" })).toBeNull();
	});

	test("recovers after retrying a failed load", async () => {
		let fail = true;
		stubApi({
			[DETAIL]: () =>
				fail ? failJson(500, { code: "INTERNAL_SERVER_ERROR" }) : okJson(album),
		});
		await renderAt("/collections/album-1");

		expect(await screen.findByText("Could not load collection")).toBeTruthy();
		fail = false;
		await userEvent.click(screen.getByRole("button", { name: "Try again" }));
		expect(
			await screen.findByRole("heading", { name: "Night Drive" }),
		).toBeTruthy();
	});
});
