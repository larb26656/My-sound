// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, test } from "vitest";
import { RadioPage } from "./RadioPage";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
	cleanup();
	server.resetHandlers();
});
afterAll(() => server.close());

function renderPage() {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<RadioPage />
		</QueryClientProvider>,
	);
}

test("retries a failed station list and shows the empty state", async () => {
	let calls = 0;
	server.use(
		http.get("*/api/v1/radio-stations", () => {
			calls++;
			return calls === 1
				? HttpResponse.json(
						{
							success: false,
							error: { code: "INTERNAL_SERVER_ERROR", message: "Unavailable" },
						},
						{ status: 500 },
					)
				: HttpResponse.json({
						success: true,
						data: [],
						meta: { pageSize: 10 },
					});
		}),
	);
	renderPage();
	expect(await screen.findByText("Could not load radio stations")).toBeTruthy();
	await userEvent
		.setup()
		.click(screen.getByRole("button", { name: "Try again" }));
	expect(await screen.findByText("No radio stations yet")).toBeTruthy();
	expect(calls).toBe(2);
});

test("retains loaded stations when the next page fails and retries its cursor", async () => {
	let nextCalls = 0;
	server.use(
		http.get("*/api/v1/radio-stations", ({ request }) => {
			const cursor = new URL(request.url).searchParams.get("cursor");
			if (!cursor)
				return HttpResponse.json({
					success: true,
					data: [
						{
							id: "1",
							name: "Jazz",
							stream_url: "https://example.com/jazz",
							created_at: "2026-01-01T00:00:00Z",
						},
					],
					meta: { pageSize: 1, nextCursor: "next-page" },
				});
			expect(cursor).toBe("next-page");
			nextCalls++;
			if (nextCalls === 1)
				return HttpResponse.json(
					{
						success: false,
						error: { code: "INTERNAL_SERVER_ERROR", message: "Unavailable" },
					},
					{ status: 500 },
				);
			return HttpResponse.json({
				success: true,
				data: [
					{
						id: "2",
						name: "Classical",
						stream_url: "https://example.com/classical",
						created_at: "2026-01-01T00:00:00Z",
					},
				],
				meta: { pageSize: 1 },
			});
		}),
	);
	renderPage();
	expect(await screen.findByText("Jazz")).toBeTruthy();
	const user = userEvent.setup();
	await user.click(screen.getByRole("button", { name: "Load more" }));
	expect(await screen.findByRole("alert")).toBeTruthy();
	expect(screen.getByText("Jazz")).toBeTruthy();
	await user.click(screen.getByRole("button", { name: "Load more" }));
	expect(await screen.findByText("Classical")).toBeTruthy();
	expect(nextCalls).toBe(2);
});
