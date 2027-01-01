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
import { CollectionsPage } from "./CollectionsPage";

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
				<CollectionsPage />
			</QueryClientProvider>
		),
	});
	const router = createRouter({
		routeTree: root,
		history: createMemoryHistory({ initialEntries: ["/"] }),
	});
	render(<RouterProvider router={router} />);
}

test("loads the next collection page when the list sentinel intersects", async () => {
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
		http.get("*/api/v1/collections", ({ request }) => {
			const cursor = new URL(request.url).searchParams.get("cursor");
			if (!cursor)
				return HttpResponse.json({
					success: true,
					data: [
						{
							id: "1",
							name: "Night Drive",
							type: "album",
							description: null,
							cover_url: null,
							created_at: "2026-01-01T00:00:00Z",
							updated_at: "2026-01-01T00:00:00Z",
						},
					],
					meta: { pageSize: 1, nextCursor: "next-page" },
				});
			expect(cursor).toBe("next-page");
			return HttpResponse.json({
				success: true,
				data: [
					{
						id: "2",
						name: "Weekly Talk",
						type: "show",
						description: null,
						cover_url: null,
						created_at: "2026-01-01T00:00:00Z",
						updated_at: "2026-01-01T00:00:00Z",
					},
				],
				meta: { pageSize: 1 },
			});
		}),
	);
	renderPage();
	expect(await screen.findByText("Night Drive")).toBeTruthy();
	expect(screen.queryByText("Weekly Talk")).toBeNull();
	intersect?.();
	expect(await screen.findByText("Weekly Talk")).toBeTruthy();
});
