// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, test, vi } from "vitest";
import { ContinueSection } from "./ContinueSection";

const track = {
	id: "track-1",
	title: "First Light",
	artist: "Aster",
	duration_seconds: 180,
	collection: { id: "show-1", name: "Night Drive", type: "show" },
};
const progress = {
	trackId: "track-1",
	positionSeconds: 45,
	updatedAt: "2026-01-01T00:00:00Z",
};

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
	cleanup();
	server.resetHandlers();
});
afterAll(() => server.close());

function renderContinue(onContinue = vi.fn()) {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<ContinueSection onContinue={onContinue} />
		</QueryClientProvider>,
	);
	return onContinue;
}

test("shows the unfinished track, collection, and progress", async () => {
	server.use(
		http.get("*/api/v1/playback", () =>
			HttpResponse.json({ success: true, data: progress }),
		),
		http.get("*/api/v1/tracks/track-1", () =>
			HttpResponse.json({ success: true, data: track }),
		),
	);
	renderContinue();
	expect(
		await screen.findByRole("button", { name: "Continue First Light" }),
	).toBeTruthy();
	expect(screen.getByText("Night Drive")).toBeTruthy();
	expect(screen.getByRole("heading", { name: "Continue" })).toBeTruthy();
});

test("resumes the unfinished track", async () => {
	server.use(
		http.get("*/api/v1/playback", () =>
			HttpResponse.json({ success: true, data: progress }),
		),
		http.get("*/api/v1/tracks/track-1", () =>
			HttpResponse.json({ success: true, data: track }),
		),
	);
	const onContinue = renderContinue();
	await userEvent
		.setup()
		.click(await screen.findByRole("button", { name: "Continue First Light" }));
	expect(onContinue).toHaveBeenCalledWith(track);
});

test("discards continue listening", async () => {
	let discarded = false;
	server.use(
		http.get("*/api/v1/playback", () =>
			discarded
				? HttpResponse.json(
						{
							success: false,
							error: { code: "NOT_FOUND", message: "Not found" },
						},
						{ status: 404 },
					)
				: HttpResponse.json({ success: true, data: progress }),
		),
		http.get("*/api/v1/tracks/track-1", () =>
			HttpResponse.json({ success: true, data: track }),
		),
		http.delete("*/api/v1/tracks/track-1/progress", () => {
			discarded = true;
			return new HttpResponse(null, { status: 204 });
		}),
	);
	renderContinue();
	await screen.findByRole("button", { name: "Continue First Light" });
	await userEvent
		.setup()
		.click(screen.getByRole("button", { name: "Discard First Light" }));
	await vi.waitFor(() =>
		expect(
			screen.queryByRole("button", { name: "Continue First Light" }),
		).toBeNull(),
	);
});
