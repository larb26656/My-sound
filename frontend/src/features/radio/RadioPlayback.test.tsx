// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
	act,
	cleanup,
	fireEvent,
	render,
	screen,
	waitFor,
	within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { Player } from "#/features/player/Player";
import { TracksPage } from "#/features/tracks/TracksPage";
import type { EditRadioStationInput, RadioStation } from "#/lib/api/radio";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { usePlayerStore } from "#/stores/player";
import { RadioPage } from "./RadioPage";

function station(
	id: string,
	name: string,
	streamUrl = `https://radio.example.com/${id}`,
): RadioStation {
	return {
		id,
		name,
		stream_url: streamUrl,
		created_at: "2026-01-01T00:00:00Z",
	};
}

const playbackError =
	"Could not play this radio station. The stream may be offline or unsupported by your browser.";
const jazz = station("jazz", "Jazz FM");
const ambient = station("ambient", "Ambient FM");
const trackUrl = "https://example.com/song.mp3";

/**
 * Gives jsdom's media element the parts of browser behavior that matter for
 * live audio: setting `src` or calling `load()` opens a new connection, and
 * `play()`/`pause()` update `paused` and fire the matching events.
 */
function stubMedia() {
	let paused = true;
	let connected = false;
	let ended = false;
	let loadedSrc: string | null = null;
	const connections: string[] = [];

	const load = (element: HTMLMediaElement) => {
		paused = true;
		ended = false;
		connected = false;
		loadedSrc = element.getAttribute("src");
	};
	const onMutations = (records: MutationRecord[]) => {
		for (const record of records) load(record.target as HTMLMediaElement);
	};
	const observer = new MutationObserver(onMutations);
	observer.observe(document.body, {
		subtree: true,
		attributes: true,
		attributeFilter: ["src"],
	});
	const sync = () => onMutations(observer.takeRecords());

	vi.spyOn(HTMLMediaElement.prototype, "paused", "get").mockImplementation(
		() => {
			sync();
			return paused;
		},
	);
	vi.spyOn(HTMLMediaElement.prototype, "ended", "get").mockImplementation(
		() => {
			sync();
			return ended;
		},
	);
	vi.spyOn(HTMLMediaElement.prototype, "load").mockImplementation(function (
		this: HTMLMediaElement,
	) {
		sync();
		load(this);
	});
	const play = vi
		.spyOn(HTMLMediaElement.prototype, "play")
		.mockImplementation(async function (this: HTMLMediaElement) {
			sync();
			if (!loadedSrc) throw new DOMException("No source", "NotSupportedError");
			if (!connected) {
				connections.push(loadedSrc);
				connected = true;
			}
			paused = false;
			this.dispatchEvent(new Event("play"));
			this.dispatchEvent(new Event("playing"));
		});
	vi.spyOn(HTMLMediaElement.prototype, "pause").mockImplementation(function (
		this: HTMLMediaElement,
	) {
		sync();
		if (paused) return;
		paused = true;
		this.dispatchEvent(new Event("pause"));
	});

	return {
		connections,
		play,
		/** The browser cannot open the next stream it is asked to play. */
		failNextPlay: () =>
			play.mockImplementationOnce(async () => {
				sync();
				throw new DOMException("Unsupported source", "NotSupportedError");
			}),
		/** The stream stops on its own, in the order browsers report it. */
		dropStream: (element: HTMLMediaElement, event: "error" | "ended") => {
			sync();
			paused = true;
			if (event === "ended") {
				ended = true;
				fireEvent.pause(element);
			}
			fireEvent(element, new Event(event));
		},
		disconnect: () => observer.disconnect(),
	};
}

let media: ReturnType<typeof stubMedia>;

function stubApi(
	stations: RadioStation[] = [jazz, ambient],
	trackAudio = async () => okJson({ url: trackUrl }),
) {
	let saved = stations;
	const fetcher = vi.fn(
		async (
			url: string,
			init?: RequestInit,
		): Promise<ReturnType<typeof okJson> | ReturnType<typeof failJson>> => {
			if (url === "/api/v1/radio-stations") return okJson(saved);
			const target = saved.find(
				({ id }) => url === `/api/v1/radio-stations/${id}`,
			);
			if (target && init?.method === "PUT") {
				const input = JSON.parse(String(init.body)) as EditRadioStationInput;
				const edited = { ...target, ...input };
				saved = saved.map((item) => (item === target ? edited : item));
				return okJson(edited);
			}
			if (target && init?.method === "DELETE") {
				saved = saved.filter((item) => item !== target);
				return okJson(undefined, undefined, 204);
			}
			if (url === "/api/v1/tracks/one/audio") return trackAudio();
			if (url.startsWith("/api/v1/tracks"))
				return okJson([{ id: "one", title: "Song", artist: "Artist" }]);
			throw new Error(`Unexpected request: ${url}`);
		},
	);
	vi.stubGlobal("fetch", fetcher);
	return fetcher;
}

function renderPage({ withTracks = false } = {}) {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<RadioPage />
			{withTracks && <TracksPage />}
			<Player />
		</QueryClientProvider>,
	);
}

function deferTrackAudio() {
	let resolve: (response: ReturnType<typeof okJson>) => void = () => {};
	const response = new Promise<ReturnType<typeof okJson>>((done) => {
		resolve = done;
	});
	return {
		trackAudio: () => response,
		release: () => act(async () => resolve(okJson({ url: trackUrl }))),
	};
}

async function selectSource(name: string) {
	await userEvent.click(
		await screen.findByRole("button", { name: `Play ${name}` }),
	);
	return screen.findByLabelText<HTMLAudioElement>(`Audio player for ${name}`);
}

async function openFullPlayer(name: string) {
	await userEvent.click(
		screen.getByRole("button", { name: `Open player for ${name}` }),
	);
	return within(await screen.findByRole("dialog", { name: "Now playing" }));
}

async function openDialog(trigger: string, title: string) {
	await userEvent.click(await screen.findByRole("button", { name: trigger }));
	return within(await screen.findByRole("dialog", { name: title }));
}

function waitForDialogToClose() {
	return waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
}

async function editStation(
	current: RadioStation,
	changes: Partial<EditRadioStationInput>,
) {
	const dialog = await openDialog(`Edit ${current.name}`, "Edit radio station");
	for (const [label, value] of [
		["Name", changes.name],
		["Stream URL", changes.stream_url],
	] as const) {
		if (value === undefined) continue;
		await userEvent.clear(dialog.getByLabelText(label));
		await userEvent.paste(value);
	}
	await userEvent.click(dialog.getByRole("button", { name: "Save changes" }));
	await waitForDialogToClose();
}

async function deleteStation(current: RadioStation) {
	const dialog = await openDialog(
		`Delete ${current.name}`,
		"Delete radio station?",
	);
	await userEvent.click(dialog.getByRole("button", { name: "Delete station" }));
	await waitForDialogToClose();
}

beforeEach(() => {
	media = stubMedia();
});

afterEach(() => {
	cleanup();
	media.disconnect();
	usePlayerStore.setState(usePlayerStore.getInitialState(), true);
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});

describe("Radio playback", () => {
	test("should play the stream URL directly in the Player when a station is selected", async () => {
		const fetcher = stubApi();
		renderPage();

		const audio = await selectSource("Jazz FM");

		await waitFor(() => expect(media.connections).toEqual([jazz.stream_url]));
		expect(audio.getAttribute("src")).toBe(jazz.stream_url);
		expect(audio.paused).toBe(false);
		expect(await screen.findByRole("button", { name: "Pause" })).toBeTruthy();
		expect(fetcher.mock.calls.map(([url]) => url)).toEqual([
			"/api/v1/radio-stations",
		]);
	});

	test("should show the station name and LIVE without seek controls or duration", async () => {
		stubApi();
		renderPage();
		await selectSource("Jazz FM");

		const miniPlayer = within(
			screen.getByRole("button", { name: "Open player for Jazz FM" }),
		);
		expect(miniPlayer.getByText("Jazz FM")).toBeTruthy();
		expect(miniPlayer.getByText("LIVE")).toBeTruthy();

		const fullPlayer = await openFullPlayer("Jazz FM");
		expect(fullPlayer.getByRole("heading", { name: "Jazz FM" })).toBeTruthy();
		expect(fullPlayer.getByText("LIVE")).toBeTruthy();
		expect(fullPlayer.queryByRole("slider")).toBeNull();
		expect(fullPlayer.queryByText(/\d+:\d{2}/)).toBeNull();
	});

	test.each([
		["a different stream URL", ambient],
		["the same stream URL", station("shared", "Shared FM", jazz.stream_url)],
	])("should replace the current station when selecting one with %s", async (_, next) => {
		stubApi([jazz, next]);
		renderPage();
		const audio = await selectSource("Jazz FM");
		await screen.findByRole("button", { name: "Pause" });

		const nextAudio = await selectSource(next.name);

		expect(nextAudio).toBe(audio);
		await waitFor(() =>
			expect(media.connections).toEqual([jazz.stream_url, next.stream_url]),
		);
		expect(audio.getAttribute("src")).toBe(next.stream_url);
		expect(
			screen.queryByRole("button", { name: "Open player for Jazz FM" }),
		).toBeNull();
		expect(await screen.findByRole("button", { name: "Pause" })).toBeTruthy();
	});

	test("should reconnect to the live broadcast when resuming after a pause", async () => {
		stubApi();
		renderPage();
		const audio = await selectSource("Jazz FM");

		await userEvent.click(await screen.findByRole("button", { name: "Pause" }));
		expect(audio.paused).toBe(true);
		expect(media.connections).toHaveLength(1);

		await userEvent.click(await screen.findByRole("button", { name: "Play" }));
		await waitFor(() =>
			expect(media.connections).toEqual([jazz.stream_url, jazz.stream_url]),
		);
		expect(audio.paused).toBe(false);
		expect(await screen.findByRole("button", { name: "Pause" })).toBeTruthy();
	});

	test("should show an error and wait for a retry when the stream cannot start", async () => {
		stubApi();
		media.failNextPlay();
		renderPage();
		const audio = await selectSource("Jazz FM");

		const alert = await screen.findByRole("alert");
		expect(alert.textContent).toContain(playbackError);
		expect(media.play).toHaveBeenCalledTimes(1);

		await userEvent.click(
			within(alert).getByRole("button", { name: "Try again" }),
		);
		await waitFor(() => expect(media.connections).toEqual([jazz.stream_url]));
		expect(screen.queryByRole("alert")).toBeNull();
		expect(audio.paused).toBe(false);
	});

	test.each([
		"error",
		"ended",
	] as const)("should show an error with a retry when the stream reports %s", async (event) => {
		stubApi();
		renderPage();
		const audio = await selectSource("Jazz FM");
		const fullPlayer = await openFullPlayer("Jazz FM");

		media.dropStream(audio, event);

		const alert = await fullPlayer.findByRole("alert");
		expect(alert.textContent).toContain(playbackError);
		expect(media.connections).toHaveLength(1);

		await userEvent.click(
			within(alert).getByRole("button", { name: "Try again" }),
		);
		await waitFor(() =>
			expect(media.connections).toEqual([jazz.stream_url, jazz.stream_url]),
		);
		expect(fullPlayer.queryByRole("alert")).toBeNull();
		expect(fullPlayer.getByRole("button", { name: "Pause" })).toBeTruthy();
	});

	test("should ignore a late failure from a station that was replaced", async () => {
		stubApi();
		let rejectFirst: (reason: unknown) => void = () => {};
		media.play.mockImplementationOnce(
			() =>
				new Promise((_, reject) => {
					rejectFirst = reject;
				}),
		);
		renderPage();
		await selectSource("Jazz FM");
		await waitFor(() => expect(media.play).toHaveBeenCalledTimes(1));
		const audio = await selectSource("Ambient FM");

		await act(async () =>
			rejectFirst(new DOMException("Interrupted", "AbortError")),
		);

		expect(screen.queryByRole("alert")).toBeNull();
		expect(screen.getByRole("button", { name: "Pause" })).toBeTruthy();
		expect(audio.paused).toBe(false);
	});

	test("should reconnect to the live broadcast after playback is paused outside the Player", async () => {
		stubApi();
		renderPage();
		const audio = await selectSource("Jazz FM");
		await waitFor(() => expect(audio.paused).toBe(false));

		act(() => audio.pause());

		await userEvent.click(await screen.findByRole("button", { name: "Play" }));
		await waitFor(() => expect(media.connections).toHaveLength(2));
	});

	test("should replace a playing track when a station is selected", async () => {
		stubApi();
		renderPage({ withTracks: true });
		const audio = await selectSource("Song");
		await waitFor(() => expect(media.connections).toEqual([trackUrl]));

		expect(await selectSource("Jazz FM")).toBe(audio);

		await waitFor(() =>
			expect(media.connections).toEqual([trackUrl, jazz.stream_url]),
		);
		expect(screen.getByText("LIVE")).toBeTruthy();
		expect(
			screen.queryByRole("button", { name: "Open player for Song" }),
		).toBeNull();
	});

	test("should stop the station and restore track controls when a track is selected", async () => {
		const pending = deferTrackAudio();
		stubApi(undefined, pending.trackAudio);
		renderPage({ withTracks: true });
		const audio = await selectSource("Jazz FM");
		await waitFor(() => expect(audio.paused).toBe(false));

		expect(await selectSource("Song")).toBe(audio);
		await waitFor(() => expect(audio.paused).toBe(true));

		await pending.release();
		await waitFor(() =>
			expect(media.connections).toEqual([jazz.stream_url, trackUrl]),
		);
		expect(screen.queryByText("LIVE")).toBeNull();
		const fullPlayer = await openFullPlayer("Song");
		expect(fullPlayer.getByRole("slider", { name: "Seek" })).toBeTruthy();
	});

	test("should keep the station when an earlier track request finishes late", async () => {
		const pending = deferTrackAudio();
		stubApi(undefined, pending.trackAudio);
		renderPage({ withTracks: true });
		await selectSource("Song");
		const audio = await selectSource("Jazz FM");

		await pending.release();

		expect(audio.getAttribute("src")).toBe(jazz.stream_url);
		expect(media.connections).toEqual([jazz.stream_url]);
		expect(screen.getByText("LIVE")).toBeTruthy();
	});
});

describe("Editing and deleting the selected station", () => {
	test("should show the new name in the Player without interrupting the stream", async () => {
		stubApi();
		renderPage();
		const audio = await selectSource("Jazz FM");
		await waitFor(() => expect(audio.paused).toBe(false));

		await editStation(ambient, { name: "Other" });
		expect(
			screen.getByRole("button", { name: "Open player for Jazz FM" }),
		).toBeTruthy();

		await editStation(jazz, { name: "Late Jazz" });
		const miniPlayer = within(
			screen.getByRole("button", { name: "Open player for Late Jazz" }),
		);
		expect(miniPlayer.getByText("Late Jazz")).toBeTruthy();
		expect(media.connections).toEqual([jazz.stream_url]);
		expect(audio.paused).toBe(false);
	});

	test("should keep the active stream until the station is selected again after its URL changes", async () => {
		const newUrl = "https://radio.example.com/new";
		stubApi();
		renderPage();
		const audio = await selectSource("Jazz FM");
		await waitFor(() => expect(audio.paused).toBe(false));

		await editStation(jazz, { stream_url: newUrl });
		expect(await screen.findByText(newUrl)).toBeTruthy();
		expect(audio.getAttribute("src")).toBe(jazz.stream_url);
		expect(media.connections).toEqual([jazz.stream_url]);
		expect(audio.paused).toBe(false);

		await selectSource("Jazz FM");
		await waitFor(() =>
			expect(media.connections).toEqual([jazz.stream_url, newUrl]),
		);
		expect(audio.getAttribute("src")).toBe(newUrl);
		expect(audio.paused).toBe(false);
	});

	test("should stop playback and clear the Player only when the selected station is deleted", async () => {
		stubApi();
		renderPage();
		const audio = await selectSource("Jazz FM");
		await waitFor(() => expect(audio.paused).toBe(false));

		await deleteStation(ambient);
		expect(
			screen.getByRole("button", { name: "Open player for Jazz FM" }),
		).toBeTruthy();
		expect(audio.paused).toBe(false);

		await deleteStation(jazz);
		expect(screen.queryByRole("button", { name: /^Open player/ })).toBeNull();
		expect(audio.paused).toBe(true);
		expect(audio.getAttribute("src")).toBeNull();
	});

	test("should play the new URL on reselection even when refreshing the list fails", async () => {
		const newUrl = "https://radio.example.com/new";
		const fetcher = stubApi();
		renderPage();
		const audio = await selectSource("Jazz FM");
		await waitFor(() => expect(audio.paused).toBe(false));
		const respond = fetcher.getMockImplementation();
		fetcher.mockImplementation(async (url, init) => {
			if (!respond) throw new Error("Missing API stub");
			if (init?.method === "PUT") return respond(url, init);
			return failJson(500, { code: "INTERNAL_SERVER_ERROR" });
		});

		await editStation(jazz, { stream_url: newUrl });
		await selectSource("Jazz FM");

		await waitFor(() =>
			expect(media.connections).toEqual([jazz.stream_url, newUrl]),
		);
	});

	test("should keep playing when deleting the selected station fails", async () => {
		const fetcher = stubApi();
		renderPage();
		const audio = await selectSource("Jazz FM");
		await waitFor(() => expect(audio.paused).toBe(false));
		const dialog = await openDialog("Delete Jazz FM", "Delete radio station?");
		fetcher.mockResolvedValueOnce(
			failJson(500, {
				code: "INTERNAL_SERVER_ERROR",
				message: "Could not delete",
			}),
		);

		await userEvent.click(
			dialog.getByRole("button", { name: "Delete station" }),
		);
		await dialog.findByRole("alert");
		await userEvent.click(dialog.getByRole("button", { name: "Cancel" }));
		await waitForDialogToClose();

		expect(
			screen.getByRole("button", { name: "Open player for Jazz FM" }),
		).toBeTruthy();
		expect(audio.paused).toBe(false);
	});
});
