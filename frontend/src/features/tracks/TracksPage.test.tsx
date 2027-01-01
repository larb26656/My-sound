// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, test, vi } from "vitest";
import { TracksPage } from "./TracksPage";

const server = setupServer(
	http.get("*/api/v1/playlists", () =>
		HttpResponse.json({
			success: true,
			data: [],
			meta: { pageSize: 10 },
		}),
	),
	http.get("*/api/v1/tracks", () =>
		HttpResponse.json({ success: true, data: [], meta: { pageSize: 50 } }),
	),
);
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
	cleanup();
	server.resetHandlers();
	vi.unstubAllGlobals();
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

test("loads the next track page when the list sentinel intersects", async () => {
	let intersect: (() => void) | undefined;
	vi.stubGlobal(
		"IntersectionObserver",
		class {
			constructor(callback: IntersectionObserverCallback) {
				intersect = () =>
					callback(
						[{ isIntersecting: true } as IntersectionObserverEntry],
						this as unknown as IntersectionObserver,
					);
			}
			observe() {}
			disconnect() {}
		},
	);
	let nextCalls = 0;
	server.use(
		http.get("*/api/v1/tracks", ({ request }) => {
			const cursor = new URL(request.url).searchParams.get("cursor");
			if (!cursor)
				return HttpResponse.json({
					success: true,
					data: [{ id: "1", title: "First Light", artist: "Aster" }],
					meta: { pageSize: 1, nextCursor: "next-page" },
				});
			expect(cursor).toBe("next-page");
			nextCalls++;
			return HttpResponse.json({
				success: true,
				data: [{ id: "2", title: "Evening Sky", artist: "Aster" }],
				meta: { pageSize: 1 },
			});
		}),
	);
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<TracksPage />
		</QueryClientProvider>,
	);
	expect(await screen.findByText("First Light")).toBeTruthy();
	expect(screen.queryByText("Evening Sky")).toBeNull();
	intersect?.();
	expect(await screen.findByText("Evening Sky")).toBeTruthy();
	expect(nextCalls).toBe(1);
});
