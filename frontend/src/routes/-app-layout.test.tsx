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
import { radioStationsEndpoint, station } from "#/features/radio/test-helpers";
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

async function renderAt(path: string) {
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

function setViewport(viewport: "mobile" | "desktop") {
	document.documentElement.dataset.viewport = viewport;
}

function mainNavigation() {
	return screen.queryAllByRole("navigation", { name: "Main navigation" });
}

test("shows the shell on the home page", async () => {
	const router = await renderAt("/");

	expect(
		await screen.findByText("No playlists yet", {}, { timeout: 5000 }),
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
	const router = await renderAt("/login");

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
	const router = await renderAt("/");

	const navigation = await screen.findByRole("navigation", {
		name: "Main navigation",
	});
	await userEvent.click(
		within(navigation).getByRole("link", { name: "Radio" }),
	);

	expect(await screen.findByRole("heading", { name: "Radio" })).toBeTruthy();
	expect(router.state.location.pathname).toBe("/radio");
	expect(
		await screen.findByText("No radio stations yet", {}, { timeout: 5000 }),
	).toBeTruthy();
});

const jazz = station("one", "Jazz FM");

function stubRadioPlayback() {
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) =>
			okJson(url.split("?")[0] === radioStationsEndpoint ? [jazz] : []),
		),
	);
	const play = vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue();
	const pause = vi
		.spyOn(HTMLMediaElement.prototype, "pause")
		.mockImplementation(() => {});
	vi.spyOn(HTMLMediaElement.prototype, "load").mockImplementation(() => {});
	return { play, pause };
}

test("waits for a selection before playing a radio station", async () => {
	const { play } = stubRadioPlayback();
	setViewport("desktop");
	await renderAt("/radio");

	await screen.findByRole("button", { name: "Play Jazz FM" });

	expect(play).not.toHaveBeenCalled();
	expect(screen.queryByRole("button", { name: /^Open player/ })).toBeNull();
});

test("keeps a radio station playing across navigation", async () => {
	const { play, pause } = stubRadioPlayback();
	setViewport("desktop");
	const router = await renderAt("/radio");
	await userEvent.click(
		await screen.findByRole("button", { name: "Play Jazz FM" }),
	);
	const audio = await screen.findByLabelText("Audio player for Jazz FM");
	fireEvent.playing(audio);

	const navigation = within(
		screen.getByRole("navigation", { name: "Main navigation" }),
	);
	await userEvent.click(navigation.getByRole("link", { name: "Tracks" }));
	await waitFor(() => expect(router.state.location.pathname).toBe("/tracks"));
	expect(
		await screen.findByText("No tracks yet", {}, { timeout: 5000 }),
	).toBeTruthy();

	expect(screen.getByLabelText("Audio player for Jazz FM")).toBe(audio);
	expect(audio.getAttribute("src")).toBe(jazz.stream_url);
	expect(screen.getByRole("button", { name: "Pause" })).toBeTruthy();
	expect(play).toHaveBeenCalledTimes(1);
	expect(pause).not.toHaveBeenCalled();
});
