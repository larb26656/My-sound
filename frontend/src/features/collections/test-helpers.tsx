import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
	createMemoryHistory,
	createRouter,
	RouterProvider,
} from "@tanstack/react-router";
import { cleanup, render, waitFor } from "@testing-library/react";
import { expect, vi } from "vitest";
import type { CollectionDetail } from "#/lib/api/collections";
import { clearTokens, setTokens } from "#/lib/auth/tokens";
import { routeTree } from "#/routeTree.gen";
import { usePlayerStore } from "#/stores/player";

export const album: CollectionDetail = {
	id: "album-1",
	name: "Night Drive",
	description: "Songs for late evenings",
	type: "album",
	cover_url: null,
	created_at: "2026-01-01T00:00:00Z",
	updated_at: "2026-01-01T00:00:00Z",
	tracks: [],
};

export const show: CollectionDetail = {
	id: "show-1",
	name: "Weekly Talk",
	description: "Interviews with makers",
	type: "show",
	cover_url: null,
	created_at: "2026-01-02T00:00:00Z",
	updated_at: "2026-01-02T00:00:00Z",
	tracks: [],
};

/** Render the app's real routes at `path` with a signed-in session. */
export async function renderAt(path: string) {
	setTokens("access-token", "refresh-token");
	vi.stubGlobal("scrollTo", vi.fn());
	const router = createRouter({
		routeTree,
		history: createMemoryHistory({ initialEntries: [path] }),
	});
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<RouterProvider router={router} />
		</QueryClientProvider>,
	);
	await waitFor(
		() => {
			expect(router.state.isLoading).toBe(false);
			expect(router.state.matches.length).toBeGreaterThan(0);
			expect(
				router.state.matches.every((match) => match.status === "success"),
			).toBe(true);
		},
		{ timeout: 5000 },
	);
	return router;
}

export function cleanupRoute() {
	cleanup();
	usePlayerStore.setState({
		track: null,
		url: null,
		status: "idle",
		playing: false,
		currentTime: 0,
		duration: 0,
	});
	clearTokens();
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
}

type Handler = (body: unknown) => unknown;

/** Stub fetch with handlers keyed by "METHOD /path"; other requests fail. */
export function stubApi(handlers: Record<string, Handler>) {
	const fetcher = vi.fn(async (url: string, init?: RequestInit) => {
		const key = `${init?.method ?? "GET"} ${url}`;
		const handler = handlers[key];
		if (!handler) throw new Error(`Unexpected request: ${key}`);
		return handler(
			typeof init?.body === "string" ? JSON.parse(init.body) : undefined,
		);
	});
	vi.stubGlobal("fetch", fetcher);
	return fetcher;
}
