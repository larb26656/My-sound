// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { Player } from "#/features/player/Player";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { usePlayerStore } from "#/stores/player";
import { TracksPage } from "./TracksPage";

function renderPage() {
	vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue();
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<TracksPage />
			<Player />
		</QueryClientProvider>,
	);
}

afterEach(() => {
	cleanup();
	usePlayerStore.setState({
		track: null,
		url: null,
		status: "idle",
		playing: false,
		currentTime: 0,
		duration: 0,
	});
	vi.unstubAllGlobals();
});

test("loads tracks and requests a fresh audio URL when selected", async () => {
	const fetcher = vi.fn(async (url: string) =>
		url.endsWith("/audio")
			? okJson({ url: "https://example.com/song.mp3" })
			: okJson([{ id: "one", title: "Song", artist: "Artist" }]),
	);
	vi.stubGlobal("fetch", fetcher);
	renderPage();
	expect(await screen.findByText("Artist")).toBeTruthy();
	await userEvent.click(screen.getByRole("button", { name: "Play Song" }));
	const player = await screen.findByLabelText("Audio player for Song");
	expect(player.getAttribute("src")).toBe("https://example.com/song.mp3");
	expect(fetcher).toHaveBeenCalledWith(
		"/api/v1/tracks/one/audio",
		expect.anything(),
	);
});

test("shows an error when audio cannot be loaded", async () => {
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) =>
			url.endsWith("/audio")
				? failJson(404, { code: "NOT_FOUND", message: "Missing audio" })
				: okJson([{ id: "one", title: "Song", artist: "Artist" }]),
		),
	);
	renderPage();
	await userEvent.click(
		await screen.findByRole("button", { name: "Play Song" }),
	);
	await screen.findByRole("alert");
	expect(
		screen.getByText("Could not play this track. Please try again."),
	).toBeTruthy();
});

test("shows an empty state when there are no tracks", async () => {
	vi.stubGlobal(
		"fetch",
		vi.fn(async () => okJson([])),
	);
	renderPage();
	expect(await screen.findByText("No tracks yet")).toBeTruthy();
});

test("keeps the same audio and request when opening and closing the player", async () => {
	const fetcher = vi.fn(async (url: string) =>
		url.endsWith("/audio")
			? okJson({ url: "https://example.com/song.mp3" })
			: okJson([{ id: "one", title: "Song", artist: "Artist" }]),
	);
	vi.stubGlobal("fetch", fetcher);
	renderPage();
	await userEvent.click(
		await screen.findByRole("button", { name: "Play Song" }),
	);
	const audio = await screen.findByLabelText("Audio player for Song");
	await userEvent.click(
		await screen.findByRole("button", { name: "Open player for Song" }),
	);
	expect(screen.getByRole("dialog", { name: "Now playing" })).toBeTruthy();
	expect(screen.getByLabelText("Audio player for Song")).toBe(audio);
	await userEvent.click(screen.getByRole("button", { name: "Close player" }));
	await vi.waitFor(() =>
		expect(screen.queryByRole("dialog", { name: "Now playing" })).toBeNull(),
	);
	expect(screen.getByLabelText("Audio player for Song")).toBe(audio);
	expect(
		fetcher.mock.calls.filter(([url]) => url.endsWith("/audio")),
	).toHaveLength(1);
	vi.restoreAllMocks();
});

test("closes the full player with Escape without replacing audio", async () => {
	vi.stubGlobal(
		"fetch",
		vi.fn(async (url: string) =>
			url.endsWith("/audio")
				? okJson({ url: "https://example.com/song.mp3" })
				: okJson([{ id: "one", title: "Song", artist: "Artist" }]),
		),
	);
	renderPage();
	await userEvent.click(
		await screen.findByRole("button", { name: "Play Song" }),
	);
	const audio = await screen.findByLabelText("Audio player for Song");
	await userEvent.click(
		screen.getByRole("button", { name: "Open player for Song" }),
	);
	await userEvent.keyboard("{Escape}");
	await vi.waitFor(() =>
		expect(screen.queryByRole("dialog", { name: "Now playing" })).toBeNull(),
	);
	expect(screen.getByLabelText("Audio player for Song")).toBe(audio);
});
