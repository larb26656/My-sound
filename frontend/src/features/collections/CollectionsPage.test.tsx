// @vitest-environment jsdom
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test } from "vitest";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { album, cleanupRoute, renderAt, show, stubApi } from "./test-helpers";

const LIST = "GET /api/v1/collections";

afterEach(cleanupRoute);

describe("browsing collections", () => {
	test("shows a loading state while collections load", async () => {
		stubApi({ [LIST]: () => new Promise(() => undefined) });
		await renderAt("/collections");

		expect(await screen.findByText("Loading collections...")).toBeTruthy();
	});

	test("lists each collection with its type", async () => {
		stubApi({ [LIST]: () => okJson([show, album]) });
		await renderAt("/collections");

		const albumLink = await screen.findByRole("link", { name: /Night Drive/ });
		expect(within(albumLink).getByText("Album")).toBeTruthy();
		const showLink = screen.getByRole("link", { name: /Weekly Talk/ });
		expect(within(showLink).getByText("Show")).toBeTruthy();
	});

	test("shows an empty state when there are no collections", async () => {
		stubApi({ [LIST]: () => okJson([]) });
		await renderAt("/collections");

		expect(await screen.findByText("No collections yet")).toBeTruthy();
	});

	test("recovers after retrying a failed load", async () => {
		let fail = true;
		stubApi({
			[LIST]: () =>
				fail
					? failJson(500, { code: "INTERNAL_SERVER_ERROR" })
					: okJson([album]),
		});
		await renderAt("/collections");

		expect(await screen.findByText("Could not load collections")).toBeTruthy();
		fail = false;
		await userEvent.click(screen.getByRole("button", { name: "Try again" }));
		expect(await screen.findByText("Night Drive")).toBeTruthy();
	});
});

describe("creating a collection", () => {
	const CREATE = "POST /api/v1/collections";

	async function openDialog() {
		await userEvent.click(
			await screen.findByRole("button", { name: "Create collection" }),
		);
		return within(await screen.findByRole("dialog"));
	}

	test.each([
		{ created: album, label: "Album", noun: "album" },
		{ created: show, label: "Show", noun: "show" },
	])("creates a new $noun and shows it in the list", async ({
		created,
		label,
		noun,
	}) => {
		let stored: (typeof album)[] = [];
		const requests: unknown[] = [];
		stubApi({
			[LIST]: () => okJson(stored),
			[CREATE]: (body) => {
				requests.push(body);
				stored = [created];
				return okJson(created, undefined, 201);
			},
		});
		await renderAt("/collections");
		await screen.findByText("No collections yet");

		const dialog = await openDialog();
		await userEvent.click(dialog.getByRole("radio", { name: label }));
		await userEvent.type(dialog.getByLabelText(`${label} name`), created.name);
		await userEvent.type(
			dialog.getByLabelText(`${label} description (optional)`),
			created.description ?? "",
		);
		await userEvent.click(
			dialog.getByRole("button", { name: `Create ${noun}` }),
		);

		expect(
			await screen.findByText(`${label} "${created.name}" created.`),
		).toBeTruthy();
		expect(
			await screen.findByRole("link", { name: new RegExp(created.name) }),
		).toBeTruthy();
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		expect(requests).toEqual([
			{
				name: created.name,
				description: created.description,
				type: created.type,
			},
		]);
	});

	test("requires a name before submitting", async () => {
		const fetcher = stubApi({ [LIST]: () => okJson([]) });
		await renderAt("/collections");

		const dialog = await openDialog();
		await userEvent.click(dialog.getByRole("button", { name: "Create album" }));

		expect(await dialog.findByText("Please enter an album name")).toBeTruthy();
		expect(fetcher).toHaveBeenCalledTimes(1);
	});

	test("disables submission while the collection is being created", async () => {
		stubApi({
			[LIST]: () => okJson([]),
			[CREATE]: () => new Promise(() => undefined),
		});
		await renderAt("/collections");

		const dialog = await openDialog();
		await userEvent.type(dialog.getByLabelText("Album name"), "Night Drive");
		await userEvent.click(dialog.getByRole("button", { name: "Create album" }));

		const pending = await dialog.findByRole("button", { name: "Creating..." });
		expect((pending as HTMLButtonElement).disabled).toBe(true);
	});

	test("keeps the form and shows the error when creation fails", async () => {
		stubApi({
			[LIST]: () => okJson([]),
			[CREATE]: () =>
				failJson(400, { code: "VALIDATION", message: "Name was rejected" }),
		});
		await renderAt("/collections");

		const dialog = await openDialog();
		await userEvent.type(dialog.getByLabelText("Album name"), "Night Drive");
		await userEvent.click(dialog.getByRole("button", { name: "Create album" }));

		expect((await dialog.findByRole("alert")).textContent).toBe(
			"Name was rejected",
		);
		expect(
			(dialog.getByLabelText("Album name") as HTMLInputElement).value,
		).toBe("Night Drive");
	});
});
