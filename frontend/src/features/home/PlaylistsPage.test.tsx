// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
	createMemoryHistory,
	createRootRoute,
	createRouter,
	RouterProvider,
} from "@tanstack/react-router";
import { cleanup, render, screen } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, test, vi } from "vitest";
import { PlaylistsPage } from "./PlaylistsPage";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
	cleanup();
	server.resetHandlers();
	vi.unstubAllGlobals();
});
afterAll(() => server.close());

function renderPage() {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	const root = createRootRoute({
		component: () => (
			<QueryClientProvider client={client}>
				<PlaylistsPage />
			</QueryClientProvider>
		),
	});
	const router = createRouter({
		routeTree: root,
		history: createMemoryHistory({ initialEntries: ["/"] }),
	});
	render(<RouterProvider router={router} />);
}

test("loads the next playlist page when the list sentinel intersects", async () => {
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
	server.use(
		http.get("*/api/v1/playlists", ({ request }) => {
			const cursor = new URL(request.url).searchParams.get("cursor");
			if (!cursor)
				return HttpResponse.json({
					success: true,
					data: [{ id: "1", name: "Morning mix" }],
					meta: { pageSize: 1, nextCursor: "next-page" },
				});
			expect(cursor).toBe("next-page");
			return HttpResponse.json({
				success: true,
				data: [{ id: "2", name: "Late night" }],
				meta: { pageSize: 1 },
			});
		}),
	);
	renderPage();
	expect(await screen.findByText("Morning mix")).toBeTruthy();
	expect(screen.queryByText("Late night")).toBeNull();
	intersect?.();
	expect(await screen.findByText("Late night")).toBeTruthy();
});
