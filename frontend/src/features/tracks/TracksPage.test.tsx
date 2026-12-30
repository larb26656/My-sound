// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, test } from "vitest";
import { TracksPage } from "./TracksPage";

const server = setupServer(
	http.get("*/api/v1/playlists", () =>
		HttpResponse.json({ success: true, data: [] }),
	),
	http.get("*/api/v1/tracks", () =>
		HttpResponse.json({ success: true, data: [], meta: { pageSize: 50 } }),
	),
);
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
	cleanup();
	server.resetHandlers();
});
afterAll(() => server.close());

test("the empty state opens the add track dialog", async () => {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<TracksPage />
		</QueryClientProvider>,
	);
	await screen.findByText("No tracks yet");
	await userEvent
		.setup()
		.click(screen.getByRole("button", { name: "Add track" }));
	expect(screen.getByRole("dialog")).toBeTruthy();
});
