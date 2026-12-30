// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
	cleanup,
	render,
	screen,
	waitFor,
	within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test, vi } from "vitest";
import type {
	CreateRadioStationInput,
	EditRadioStationInput,
	RadioStation,
} from "#/lib/api/radio";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { RadioPage } from "./RadioPage";

type ApiResponse =
	| ReturnType<typeof okJson>
	| ReturnType<typeof failJson>
	| { ok: true; status: 204 };

const endpoint = "/api/v1/radio-stations";

function station(id: string, name: string): RadioStation {
	return {
		id,
		name,
		stream_url: `https://radio.example.com/${id}`,
		created_at: "2026-01-01T00:00:00Z",
	};
}

/** Stands in for the backend and keeps created stations newest first. */
function stubRadioApi(initial: RadioStation[] = []) {
	const stations = [...initial];
	const fetcher = vi.fn(
		async (url: string, init?: RequestInit): Promise<ApiResponse> => {
			const method = init?.method ?? "GET";
			if (url === endpoint && method === "GET") return okJson([...stations]);
			if (url === endpoint && method === "POST") {
				const input = JSON.parse(String(init?.body)) as CreateRadioStationInput;
				const created = { ...station(`new-${stations.length}`, ""), ...input };
				stations.unshift(created);
				return okJson(created, undefined, 201);
			}
			const index = stations.findIndex(({ id }) => url === `${endpoint}/${id}`);
			if (index >= 0 && method === "PUT") {
				const input = JSON.parse(String(init?.body)) as EditRadioStationInput;
				stations[index] = { ...stations[index], ...input };
				return okJson(stations[index]);
			}
			if (index >= 0 && method === "DELETE") {
				stations.splice(index, 1);
				return { ok: true, status: 204 };
			}
			throw new Error(`Unexpected request: ${method} ${url}`);
		},
	);
	vi.stubGlobal("fetch", fetcher);
	return fetcher;
}

function renderPage() {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<RadioPage />
		</QueryClientProvider>,
	);
}

async function openCreateDialog(trigger = "Add radio station") {
	await userEvent.click(await screen.findByRole("button", { name: trigger }));
	const dialog = within(
		await screen.findByRole("dialog", { name: "Add radio station" }),
	);
	return {
		name: dialog.getByLabelText<HTMLInputElement>("Name"),
		streamUrl: dialog.getByLabelText<HTMLInputElement>("Stream URL"),
		submit: () =>
			userEvent.click(dialog.getByRole("button", { name: "Add station" })),
		cancel: () =>
			userEvent.click(dialog.getByRole("button", { name: "Cancel" })),
	};
}

async function openEditDialog(stationName: string) {
	await userEvent.click(
		await screen.findByRole("button", { name: `Edit ${stationName}` }),
	);
	const dialog = within(
		await screen.findByRole("dialog", { name: "Edit radio station" }),
	);
	return {
		name: dialog.getByLabelText<HTMLInputElement>("Name"),
		streamUrl: dialog.getByLabelText<HTMLInputElement>("Stream URL"),
		submit: () =>
			userEvent.click(dialog.getByRole("button", { name: "Save changes" })),
		cancel: () =>
			userEvent.click(dialog.getByRole("button", { name: "Cancel" })),
	};
}

async function openDeleteDialog(stationName: string) {
	await userEvent.click(
		await screen.findByRole("button", { name: `Delete ${stationName}` }),
	);
	const dialog = within(
		await screen.findByRole("dialog", { name: "Delete radio station?" }),
	);
	return {
		dialog,
		confirm: () =>
			userEvent.click(dialog.getByRole("button", { name: "Delete station" })),
		cancel: () =>
			userEvent.click(dialog.getByRole("button", { name: "Cancel" })),
	};
}

async function replaceValue(input: HTMLInputElement, value: string) {
	await userEvent.clear(input);
	await userEvent.paste(value);
}

function waitForDialogToClose() {
	return waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
}

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

describe("RadioPage", () => {
	test("should show the empty-state prompt when there are no stations", async () => {
		stubRadioApi();
		renderPage();

		expect(await screen.findByText("No radio stations yet")).toBeTruthy();
		expect(
			screen.getByText(
				"Add your first station with a name and a direct stream URL.",
			),
		).toBeTruthy();
	});

	test("should list stations in the order returned by the server", async () => {
		stubRadioApi([station("b", "Jazz FM"), station("a", "Ambient FM")]);
		renderPage();

		const items = await screen.findAllByRole("listitem");
		expect(items.map((item) => item.textContent)).toEqual([
			"Jazz FMhttps://radio.example.com/b",
			"Ambient FMhttps://radio.example.com/a",
		]);
	});

	test("should offer a retry when stations cannot be loaded", async () => {
		const fetcher = stubRadioApi([station("a", "Jazz FM")]);
		fetcher.mockResolvedValueOnce(
			failJson(500, { code: "INTERNAL_SERVER_ERROR" }),
		);
		renderPage();

		expect(
			await screen.findByText("Could not load radio stations"),
		).toBeTruthy();
		await userEvent.click(screen.getByRole("button", { name: "Try again" }));
		expect(await screen.findByText("Jazz FM")).toBeTruthy();
	});

	test("should add a station from the empty state", async () => {
		const fetcher = stubRadioApi();
		renderPage();

		const form = await openCreateDialog("Add your first station");
		await userEvent.type(form.name, "Jazz FM");
		await userEvent.type(form.streamUrl, "http://radio.example.com:8000/live");
		await form.submit();

		await waitForDialogToClose();
		expect((await screen.findByRole("listitem")).textContent).toContain(
			"Jazz FM",
		);
		expect(fetcher).toHaveBeenCalledWith(
			endpoint,
			expect.objectContaining({
				method: "POST",
				body: JSON.stringify({
					name: "Jazz FM",
					stream_url: "http://radio.example.com:8000/live",
				}),
			}),
		);
	});

	test("should require a name and a stream URL", async () => {
		const fetcher = stubRadioApi();
		renderPage();

		const form = await openCreateDialog();
		await userEvent.type(form.name, "   ");
		await form.submit();

		expect(await screen.findByText("Please enter a station name")).toBeTruthy();
		expect(screen.getByText("Please enter a stream URL")).toBeTruthy();
		expect(form.name.getAttribute("aria-invalid")).toBe("true");
		expect(fetcher).toHaveBeenCalledTimes(1);
	});

	test.each([
		"radio.example.com/live",
		"ftp://radio.example.com/live",
		"http:live",
		"https:///live",
		"https://radio.example.com:70000/live",
		"https://radio.example.com/my live",
	])("should reject the invalid stream URL %s", async (streamUrl) => {
		const fetcher = stubRadioApi();
		renderPage();

		const form = await openCreateDialog();
		await userEvent.type(form.name, "Jazz FM");
		await userEvent.click(form.streamUrl);
		await userEvent.paste(streamUrl);
		await form.submit();

		expect(
			await screen.findByText("Enter a valid HTTP or HTTPS URL"),
		).toBeTruthy();
		expect(fetcher).toHaveBeenCalledTimes(1);
	});

	test("should report a failed save and keep the input for a retry", async () => {
		const fetcher = stubRadioApi([station("a", "Ambient FM")]);
		renderPage();
		await screen.findByText("Ambient FM");
		fetcher.mockResolvedValueOnce(
			failJson(400, { code: "VALIDATION", message: "Station was rejected" }),
		);

		const form = await openCreateDialog();
		await userEvent.type(form.name, "Jazz FM");
		await userEvent.type(form.streamUrl, "https://radio.example.com/live");
		await form.submit();

		expect((await screen.findByRole("alert")).textContent).toBe(
			"Station was rejected",
		);
		expect(form.name.value).toBe("Jazz FM");
		expect(form.streamUrl.value).toBe("https://radio.example.com/live");

		await form.submit();
		await waitForDialogToClose();
		const items = await screen.findAllByRole("listitem");
		expect(items).toHaveLength(2);
		expect(items[0].textContent).toContain("Jazz FM");
	});

	test("should start with a clean form when reopened after a failed save", async () => {
		const fetcher = stubRadioApi();
		renderPage();
		await screen.findByText("No radio stations yet");
		fetcher.mockRejectedValueOnce(new TypeError("Failed to fetch"));

		const form = await openCreateDialog();
		await userEvent.type(form.name, "Jazz FM");
		await userEvent.type(form.streamUrl, "https://radio.example.com/live");
		await form.submit();
		expect((await screen.findByRole("alert")).textContent).toBe(
			"Could not save this radio station. Please try again.",
		);

		await form.cancel();
		await waitForDialogToClose();
		const reopened = await openCreateDialog();
		expect(reopened.name.value).toBe("");
		expect(reopened.streamUrl.value).toBe("");
		expect(screen.queryByRole("alert")).toBeNull();
	});
});

describe("Editing a radio station", () => {
	test("should save the new name and stream URL", async () => {
		const fetcher = stubRadioApi([station("a", "Jazz FM")]);
		renderPage();

		const form = await openEditDialog("Jazz FM");
		expect(form.name.value).toBe("Jazz FM");
		expect(form.streamUrl.value).toBe("https://radio.example.com/a");
		await replaceValue(form.name, "Late Jazz");
		await replaceValue(form.streamUrl, "http://radio.example.com/late");
		await form.submit();

		await waitForDialogToClose();
		expect((await screen.findByRole("listitem")).textContent).toBe(
			"Late Jazzhttp://radio.example.com/late",
		);
		expect(fetcher).toHaveBeenCalledWith(
			`${endpoint}/a`,
			expect.objectContaining({
				method: "PUT",
				body: JSON.stringify({
					name: "Late Jazz",
					stream_url: "http://radio.example.com/late",
				}),
			}),
		);
	});

	test("should reject an invalid stream URL", async () => {
		const fetcher = stubRadioApi([station("a", "Jazz FM")]);
		renderPage();

		const form = await openEditDialog("Jazz FM");
		await replaceValue(form.streamUrl, "ftp://radio.example.com/live");
		await form.submit();

		expect(
			await screen.findByText("Enter a valid HTTP or HTTPS URL"),
		).toBeTruthy();
		expect(fetcher).toHaveBeenCalledTimes(1);
	});

	test("should report a failed save and keep the input for a retry", async () => {
		const fetcher = stubRadioApi([station("a", "Jazz FM")]);
		renderPage();
		const form = await openEditDialog("Jazz FM");
		fetcher.mockResolvedValueOnce(
			failJson(400, { code: "VALIDATION", message: "Station was rejected" }),
		);

		await replaceValue(form.name, "Late Jazz");
		await replaceValue(form.streamUrl, "http://radio.example.com/late");
		await form.submit();

		expect((await screen.findByRole("alert")).textContent).toBe(
			"Station was rejected",
		);
		expect(form.name.value).toBe("Late Jazz");
		expect(form.streamUrl.value).toBe("http://radio.example.com/late");

		await form.submit();
		await waitForDialogToClose();
		expect(await screen.findByText("Late Jazz")).toBeTruthy();
	});

	test("should discard unsaved changes and errors when cancelled", async () => {
		const fetcher = stubRadioApi([station("a", "Jazz FM")]);
		renderPage();
		const form = await openEditDialog("Jazz FM");
		fetcher.mockRejectedValueOnce(new TypeError("Failed to fetch"));
		await replaceValue(form.name, "Late Jazz");
		await form.submit();
		await screen.findByRole("alert");

		await form.cancel();
		await waitForDialogToClose();

		const reopened = await openEditDialog("Jazz FM");
		expect(reopened.name.value).toBe("Jazz FM");
		expect(screen.queryByRole("alert")).toBeNull();
	});
});

describe("Deleting a radio station", () => {
	test("should remove the station after confirmation", async () => {
		const fetcher = stubRadioApi([
			station("b", "Jazz FM"),
			station("a", "Ambient FM"),
		]);
		renderPage();

		const confirmation = await openDeleteDialog("Jazz FM");
		expect(confirmation.dialog.getByText(/Jazz FM/)).toBeTruthy();
		expect(fetcher).toHaveBeenCalledTimes(1);
		await confirmation.confirm();

		await waitForDialogToClose();
		const items = await screen.findAllByRole("listitem");
		expect(items).toHaveLength(1);
		expect(items[0].textContent).toContain("Ambient FM");
		expect(fetcher).toHaveBeenCalledWith(
			`${endpoint}/b`,
			expect.objectContaining({ method: "DELETE" }),
		);
	});

	test("should keep the station when the confirmation is cancelled", async () => {
		const fetcher = stubRadioApi([station("a", "Jazz FM")]);
		renderPage();

		const confirmation = await openDeleteDialog("Jazz FM");
		await confirmation.cancel();

		await waitForDialogToClose();
		expect(screen.getByText("Jazz FM")).toBeTruthy();
		expect(fetcher).toHaveBeenCalledTimes(1);
	});

	test("should show the empty state after the last station is deleted", async () => {
		stubRadioApi([station("a", "Jazz FM")]);
		renderPage();

		const confirmation = await openDeleteDialog("Jazz FM");
		await confirmation.confirm();

		await waitForDialogToClose();
		expect(await screen.findByText("No radio stations yet")).toBeTruthy();
	});

	test("should report a failed deletion and allow another attempt", async () => {
		const fetcher = stubRadioApi([station("a", "Jazz FM")]);
		renderPage();
		const confirmation = await openDeleteDialog("Jazz FM");
		fetcher.mockRejectedValueOnce(new TypeError("Failed to fetch"));

		await confirmation.confirm();

		expect((await confirmation.dialog.findByRole("alert")).textContent).toBe(
			"Could not delete this radio station. Please try again.",
		);
		await confirmation.confirm();
		await waitForDialogToClose();
		expect(await screen.findByText("No radio stations yet")).toBeTruthy();
	});
});
