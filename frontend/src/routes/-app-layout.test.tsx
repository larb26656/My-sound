// @vitest-environment jsdom
// The leading "-" keeps TanStack Router from treating this test as a route.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
	createMemoryHistory,
	createRouter,
	RouterProvider,
} from "@tanstack/react-router";
import {
	cleanup,
	fireEvent,
	render,
	screen,
	waitFor,
	within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { okJson } from "#/lib/api/test-helpers";
import { clearTokens, setTokens } from "#/lib/auth/tokens";
import { routeTree } from "#/routeTree.gen";
import { usePlayerStore } from "#/stores/player";

beforeEach(() => {
	setTokens("access-token", "refresh-token");
	vi.stubGlobal("scrollTo", vi.fn());
	const style = document.createElement("style");
	style.dataset.viewport = "layout";
	// jsdom does not apply Tailwind breakpoints, so these rules stand in for
	// `hidden md:block` (sidebar) and `md:hidden` (mobile dock).
	style.textContent = `
		html[data-viewport="mobile"] .hidden { display: none !important; }
		html[data-viewport="desktop"] .hidden.md\\:block { display: block !important; }
		html[data-viewport="desktop"] .md\\:hidden { display: none !important; }
	`;
	document.head.appendChild(style);
	vi.stubGlobal(
		"fetch",
		vi.fn(async () => okJson([])),
	);
});

afterEach(() => {
	cleanup();
	clearTokens();
	usePlayerStore.setState(usePlayerStore.getInitialState(), true);
	document.documentElement.removeAttribute("data-viewport");
	document.querySelector("[data-viewport='layout']")?.remove();
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});

function renderAt(path: string) {
	const router = createRouter({
		routeTree,
		history: createMemoryHistory({ initialEntries: [path] }),
	});
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<RouterProvider router={router} />
		</QueryClientProvider>,
	);
	return router;
}

function setViewport(viewport: "mobile" | "desktop") {
	document.documentElement.dataset.viewport = viewport;
}

function mainNavigation() {
	return screen.queryAllByRole("navigation", { name: "Main navigation" });
}

test("shows the shell on the home page", async () => {
	const router = renderAt("/");

	expect(
		await screen.findByText(
			"No playlists yet. Create one to start collecting tracks.",
		),
	).toBeTruthy();
	await waitFor(() => expect(router.state.location.pathname).toBe("/"));

	setViewport("mobile");
	expect(screen.queryByRole("complementary")).toBeNull();
	expect(mainNavigation()).toHaveLength(1);
	setViewport("desktop");
	expect(screen.getByRole("complementary")).toBeTruthy();
	expect(mainNavigation()).toHaveLength(1);
});

test("hides the shell on the login route", async () => {
	clearTokens();
	const router = renderAt("/login");

	expect(await screen.findByRole("heading", { name: "Sign in" })).toBeTruthy();
	await waitFor(() => expect(router.state.location.pathname).toBe("/login"));
	for (const viewport of ["mobile", "desktop"] as const) {
		setViewport(viewport);
		expect(screen.queryByRole("complementary")).toBeNull();
		expect(mainNavigation()).toHaveLength(0);
	}
});

test.each([
	"desktop",
	"mobile",
] as const)("opens the Radio page from the %s main navigation", async (viewport) => {
	setViewport(viewport);
	const router = renderAt("/");

	const navigation = await screen.findByRole("navigation", {
		name: "Main navigation",
	});
	await userEvent.click(
		within(navigation).getByRole("link", { name: "Radio" }),
	);

	expect(await screen.findByRole("heading", { name: "Radio" })).toBeTruthy();
	expect(router.state.location.pathname).toBe("/radio");
	expect(await screen.findByText("No radio stations yet")).toBeTruthy();
});

test("keeps a radio station playing across navigation and waits for a selection on open", async () => {
	const streamUrl = "https://radio.example.com/live";
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) =>
			okJson(
				url === "/api/v1/radio-stations"
					? [{ id: "one", name: "Jazz FM", stream_url: streamUrl }]
					: [],
			),
		),
	);
	const play = vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue();
	const pause = vi
		.spyOn(HTMLMediaElement.prototype, "pause")
		.mockImplementation(() => {});
	vi.spyOn(HTMLMediaElement.prototype, "load").mockImplementation(() => {});
	setViewport("desktop");
	const router = renderAt("/radio");

	const select = await screen.findByRole("button", { name: "Play Jazz FM" });
	expect(play).not.toHaveBeenCalled();
	expect(screen.queryByRole("button", { name: /^Open player/ })).toBeNull();

	await userEvent.click(select);
	const audio = await screen.findByLabelText("Audio player for Jazz FM");
	fireEvent.playing(audio);

	const navigation = within(
		screen.getByRole("navigation", { name: "Main navigation" }),
	);
	await userEvent.click(navigation.getByRole("link", { name: "Tracks" }));
	await waitFor(() => expect(router.state.location.pathname).toBe("/tracks"));
	expect(await screen.findByText("No tracks yet")).toBeTruthy();

	expect(screen.getByLabelText("Audio player for Jazz FM")).toBe(audio);
	expect(audio.getAttribute("src")).toBe(streamUrl);
	expect(screen.getByRole("button", { name: "Pause" })).toBeTruthy();
	expect(play).toHaveBeenCalledTimes(1);
	expect(pause).not.toHaveBeenCalled();
});
