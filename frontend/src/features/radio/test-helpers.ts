import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, onTestFinished, vi } from "vitest";
import type {
	CreateRadioStationInput,
	EditRadioStationInput,
	RadioStation,
} from "#/lib/api/radio";
import { type failJson, okJson } from "#/lib/api/test-helpers";

type ApiResponse =
	| ReturnType<typeof okJson>
	| ReturnType<typeof failJson>
	| { ok: true; status: 204 };

export const radioStationsEndpoint = "/api/v1/radio-stations";

export function station(
	id: string,
	name: string,
	streamUrl = `https://radio.example.com/${id}`,
): RadioStation {
	return {
		id,
		name,
		stream_url: streamUrl,
		created_at: "2026-01-01T00:00:00Z",
	};
}

/**
 * Stands in for the backend and keeps created stations newest first.
 * `otherRoutes` answers requests outside the radio API, keyed by
 * "METHOD /path". Any other request fails the test.
 */
export function stubRadioApi(
	initial: RadioStation[] = [],
	otherRoutes: Record<string, () => Promise<ApiResponse>> = {},
) {
	const stations = [...initial];
	const unexpected: string[] = [];
	// The app handles failed requests, so report unexpected ones afterwards.
	onTestFinished(() => {
		expect(unexpected, "Unexpected API requests").toEqual([]);
	});
	const fetcher = vi.fn(
		async (url: string, init?: RequestInit): Promise<ApiResponse> => {
			const method = init?.method ?? "GET";
			const parsed = new URL(url, "http://radio.test");
			if (parsed.pathname === radioStationsEndpoint && method === "GET") {
				const pageSize = Number(parsed.searchParams.get("pageSize") ?? "10");
				const cursor = parsed.searchParams.get("cursor");
				const start = cursor
					? stations.findIndex(({ id }) => id === cursor) + 1
					: 0;
				const page = stations.slice(start, start + pageSize);
				const nextCursor =
					start + pageSize < stations.length
						? page[page.length - 1]?.id
						: undefined;
				return okJson([...page], { pageSize, nextCursor });
			}
			if (url === radioStationsEndpoint && method === "POST") {
				const input = JSON.parse(String(init?.body)) as CreateRadioStationInput;
				const created = { ...station(`new-${stations.length}`, ""), ...input };
				stations.unshift(created);
				return okJson(created, undefined, 201);
			}
			const index = stations.findIndex(
				({ id }) => url === `${radioStationsEndpoint}/${id}`,
			);
			if (index >= 0 && method === "PUT") {
				const input = JSON.parse(String(init?.body)) as EditRadioStationInput;
				stations[index] = { ...stations[index], ...input };
				return okJson(stations[index]);
			}
			if (index >= 0 && method === "DELETE") {
				stations.splice(index, 1);
				return { ok: true, status: 204 };
			}
			const request = `${method} ${url}`;
			const respond = otherRoutes[request];
			if (respond) return respond();
			unexpected.push(request);
			throw new Error(`Unexpected request: ${request}`);
		},
	);
	vi.stubGlobal("fetch", fetcher);
	return fetcher;
}

async function openDialog(trigger: string, title: string) {
	await userEvent.click(await screen.findByRole("button", { name: trigger }));
	return within(await screen.findByRole("dialog", { name: title }));
}

async function openFormDialog(
	trigger: string,
	title: string,
	submitLabel: string,
) {
	const dialog = await openDialog(trigger, title);
	return {
		name: dialog.getByLabelText<HTMLInputElement>("Name"),
		streamUrl: dialog.getByLabelText<HTMLInputElement>("Stream URL"),
		submit: () =>
			userEvent.click(dialog.getByRole("button", { name: submitLabel })),
		cancel: () =>
			userEvent.click(dialog.getByRole("button", { name: "Cancel" })),
	};
}

export function openCreateDialog(trigger = "Add radio station") {
	return openFormDialog(trigger, "Add radio station", "Add station");
}

export function openEditDialog(stationName: string) {
	return openFormDialog(
		`Edit ${stationName}`,
		"Edit radio station",
		"Save changes",
	);
}

export async function openDeleteDialog(stationName: string) {
	const dialog = await openDialog(
		`Delete ${stationName}`,
		"Delete radio station?",
	);
	return {
		dialog,
		confirm: () =>
			userEvent.click(dialog.getByRole("button", { name: "Delete station" })),
		cancel: () =>
			userEvent.click(dialog.getByRole("button", { name: "Cancel" })),
	};
}

export async function replaceValue(input: HTMLInputElement, value: string) {
	await userEvent.clear(input);
	await userEvent.paste(value);
}

export function waitForDialogToClose() {
	return waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
}
