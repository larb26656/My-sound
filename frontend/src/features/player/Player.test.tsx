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
import { HttpResponse, http } from "msw";
import { setupServer } from "msw/node";
import {
	afterAll,
	afterEach,
	beforeAll,
	beforeEach,
	expect,
	test,
	vi,
} from "vitest";
import { extractImageColors } from "#/lib/extract-image-colors";
import { trackKeys } from "#/lib/query-keys";
import { usePlayerStore } from "#/stores/player";
import { Player } from "./Player";

vi.mock("#/lib/extract-image-colors", () => ({ extractImageColors: vi.fn() }));

const server = setupServer(
	http.get("*/api/v1/tracks/:id/audio", () =>
		HttpResponse.json({ success: true, data: { url: "/audio" } }),
	),
	http.get("*/api/v1/radio-stations", () =>
		HttpResponse.json({
			success: true,
			data: [],
			meta: { pageSize: 10 },
		}),
	),
);

const track = { id: "track-1", title: "First Light", artist: "Aster" };
const station = {
	id: "radio-1",
	name: "Jazz FM",
	stream_url: "https://example.com/live",
	created_at: "2026-01-01T00:00:00Z",
};

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
beforeEach(() => {
	vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue(undefined);
	vi.spyOn(HTMLMediaElement.prototype, "pause").mockImplementation(() => {});
	vi.spyOn(HTMLMediaElement.prototype, "load").mockImplementation(() => {});
	usePlayerStore.setState({
		track: null,
		radioStation: null,
		radioConnection: null,
		url: null,
		status: "idle",
		playing: false,
		currentTime: 0,
		duration: 0,
		resumeAt: 0,
		coverColor: null,
		coverTextColor: null,
	});
	vi.mocked(extractImageColors).mockReset().mockResolvedValue([]);
	window.history.replaceState({}, "", "/");
});

test("uses the current cover color and ignores a stale extraction", async () => {
	let resolveOld!: (colors: { color: string; percentage: number }[]) => void;
	vi.mocked(extractImageColors)
		.mockImplementationOnce(
			() =>
				new Promise((resolve) => {
					resolveOld = resolve;
				}),
		)
		.mockResolvedValueOnce([{ color: "#123456", percentage: 80 }]);
	usePlayerStore.setState({
		radioStation: { id: "radio-1", name: "Jazz FM", cover_url: "/old.png" },
		status: "ready",
	});
	renderPlayer();
	await waitFor(() =>
		expect(extractImageColors).toHaveBeenCalledWith("/old.png", 1),
	);
	act(() =>
		usePlayerStore.setState({
			radioStation: { id: "radio-2", name: "New FM", cover_url: "/new.png" },
		}),
	);
	await waitFor(() =>
		expect(usePlayerStore.getState().coverColor).toBe("#123456"),
	);
	expect(usePlayerStore.getState().coverTextColor).toBe("#ffffff");
	await act(async () => resolveOld([{ color: "#ff0000", percentage: 100 }]));
	expect(usePlayerStore.getState().coverColor).toBe("#123456");
	const mini = screen.getByRole("button", { name: "Open player for New FM" })
		.parentElement?.parentElement;
	expect(mini?.style.backgroundColor).toBe("rgb(18, 52, 86)");
	expect(mini?.style.color).toBe("rgb(255, 255, 255)");
	await userEvent.click(
		screen.getByRole("button", { name: "Open player for New FM" }),
	);
	const dialog = screen.getByRole("dialog");
	expect(dialog.style.backgroundColor).toBe("rgb(18, 52, 86)");
	expect(dialog.style.color).toBe("rgb(255, 255, 255)");
});

test.each([
	"#fec401",
	"#013b25",
] as const)("tints the mini progress track from the cover contrast color for %s", async (coverColor) => {
	const covered = { ...track, display_cover_url: "/cover.png" };
	vi.mocked(extractImageColors).mockResolvedValueOnce([
		{ color: coverColor, percentage: 100 },
	]);
	usePlayerStore.setState({
		track: covered,
		status: "ready",
		url: "/audio",
		playing: false,
		currentTime: 50,
		duration: 100,
	});
	renderPlayer(covered);
	await waitFor(() =>
		expect(usePlayerStore.getState().coverColor).toBe(coverColor),
	);
	const mini = screen.getByRole("button", {
		name: "Open player for First Light",
	}).parentElement?.parentElement;
	const progressTrack = [...(mini?.querySelectorAll("div") ?? [])].find((el) =>
		el.className.includes("h-0.5"),
	);
	const progressFill = progressTrack?.firstElementChild;
	expect(progressTrack?.className).toContain("bg-current/30");
	expect(progressTrack?.className).not.toContain("bg-muted");
	expect(progressFill?.className).toContain("bg-current");
	expect(progressFill?.className).not.toContain("bg-primary");
});

test("inverts the LIVE chip against the player cover colors", async () => {
	vi.mocked(extractImageColors).mockResolvedValueOnce([
		{ color: "#123456", percentage: 100 },
	]);
	usePlayerStore.setState({
		radioStation: { id: "radio-1", name: "Jazz FM", cover_url: "/station.png" },
		status: "ready",
	});
	renderPlayer();
	await waitFor(() =>
		expect(usePlayerStore.getState().coverColor).toBe("#123456"),
	);
	const miniChip = screen.getByText("LIVE").parentElement;
	expect(miniChip?.style.backgroundColor).toBe("rgb(255, 255, 255)");
	expect(miniChip?.style.color).toBe("rgb(18, 52, 86)");
	await userEvent.click(
		screen.getByRole("button", { name: "Open player for Jazz FM" }),
	);
	const expandedChip = within(screen.getByRole("dialog")).getByText(
		"LIVE",
	).parentElement;
	expect(expandedChip?.style.backgroundColor).toBe("rgb(255, 255, 255)");
	expect(expandedChip?.style.color).toBe("rgb(18, 52, 86)");
});

test("keeps the destructive LIVE badge when radio has no cover color", async () => {
	act(() => usePlayerStore.getState().selectRadioStation(station));
	renderPlayer();
	const live = screen.getByText("LIVE");
	expect(live.className).toContain("text-destructive");
	expect(live.style.backgroundColor).toBe("");
});

test("clears the color if extracting a new cover fails", async () => {
	vi.mocked(extractImageColors).mockRejectedValueOnce(new Error("load failed"));
	usePlayerStore.setState({
		radioStation: { id: "radio-1", name: "Jazz FM", cover_url: "/bad.png" },
		coverColor: "#abcdef",
	});
	renderPlayer();
	await waitFor(() => expect(extractImageColors).toHaveBeenCalled());
	await waitFor(() => expect(usePlayerStore.getState().coverColor).toBeNull());
});

test("extracts a station cover when selected in the store", async () => {
	vi.mocked(extractImageColors).mockResolvedValueOnce([
		{ color: "#123456", percentage: 100 },
	]);
	act(() =>
		usePlayerStore
			.getState()
			.selectRadioStation({ ...station, cover_url: "/station.png" }),
	);
	await waitFor(() =>
		expect(usePlayerStore.getState().coverColor).toBe("#123456"),
	);
	expect(extractImageColors).toHaveBeenCalledWith("/station.png", 1);
	act(() => usePlayerStore.getState().clearRadioStation(station.id));
	expect(usePlayerStore.getState().coverColor).toBeNull();
	expect(usePlayerStore.getState().coverTextColor).toBeNull();
});
afterEach(() => {
	cleanup();
	server.resetHandlers();
	vi.restoreAllMocks();
});
afterAll(() => server.close());

function renderPlayer(currentTrack = track) {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false, staleTime: Infinity } },
	});
	client.setQueryData(trackKeys.detail(currentTrack.id), currentTrack);
	return render(
		<QueryClientProvider client={client}>
			<Player />
		</QueryClientProvider>,
	);
}

test("shows track details and seeks in the expanded player", async () => {
	usePlayerStore.setState({
		track,
		status: "ready",
		url: "/audio",
		playing: false,
		currentTime: 45,
		duration: 220,
	});
	renderPlayer();
	const user = userEvent.setup();
	await user.click(
		screen.getByRole("button", { name: "Open player for First Light" }),
	);
	expect(await screen.findByText("Now playing")).toBeTruthy();
	expect(screen.getByRole("heading", { name: "First Light" })).toBeTruthy();
	expect(within(screen.getByRole("dialog")).getByText("Aster")).toBeTruthy();
	expect(screen.getByText("0:45")).toBeTruthy();
	const audio = screen.getByLabelText(
		"Audio player for First Light",
	) as HTMLAudioElement;
	fireEvent.change(screen.getByRole("slider", { name: "Seek" }), {
		target: { value: "80" },
	});
	expect(audio.currentTime).toBe(80);
	await user.click(screen.getByRole("button", { name: "Close player" }));
	await waitFor(() => expect(screen.queryByText("Now playing")).toBeNull());
});

test("pauses and resumes radio and offers retry after a stream error", async () => {
	act(() => usePlayerStore.getState().selectRadioStation(station));
	renderPlayer();
	const user = userEvent.setup();
	expect(
		screen.getByRole("button", { name: "Open player for Jazz FM" }),
	).toBeTruthy();
	await user.click(screen.getByRole("button", { name: "Pause" }));
	expect(screen.getByRole("button", { name: "Play" })).toBeTruthy();
	await user.click(screen.getByRole("button", { name: "Play" }));
	expect(screen.getByRole("button", { name: "Pause" })).toBeTruthy();
	fireEvent.error(screen.getByLabelText("Audio player for Jazz FM"));
	expect(screen.getByRole("alert").textContent).toBe("Couldn't play");
	expect(screen.queryByText("Could not play this radio station")).toBeNull();
	await user.click(screen.getByRole("button", { name: "Try again" }));
	expect(screen.queryByRole("alert")).toBeNull();
	expect(screen.getByRole("button", { name: "Pause" })).toBeTruthy();
});

test("retries a track from the mini player after a playback error", async () => {
	usePlayerStore.setState({
		track,
		status: "ready",
		url: "/audio",
		playing: false,
	});
	renderPlayer();
	const user = userEvent.setup();
	fireEvent.error(screen.getByLabelText("Audio player for First Light"));
	expect(screen.getByRole("alert").textContent).toBe("Couldn't play");
	expect(screen.queryByText("Aster")).toBeNull();
	await user.click(screen.getByRole("button", { name: "Try again" }));
	await waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
	expect(usePlayerStore.getState().status).toBe("ready");
});

test("shows the detailed radio error in the expanded player", async () => {
	act(() => usePlayerStore.getState().selectRadioStation(station));
	renderPlayer();
	const user = userEvent.setup();
	fireEvent.error(screen.getByLabelText("Audio player for Jazz FM"));
	await user.click(
		screen.getByRole("button", { name: "Open player for Jazz FM" }),
	);
	expect(await screen.findByText("Now playing")).toBeTruthy();
	expect(
		within(screen.getByRole("dialog")).getByRole("alert").textContent,
	).toContain("Could not play this radio station");
});

test("shows the detailed track error in the expanded player", async () => {
	usePlayerStore.setState({
		track,
		status: "ready",
		url: "/audio",
		playing: false,
	});
	renderPlayer();
	const user = userEvent.setup();
	fireEvent.error(screen.getByLabelText("Audio player for First Light"));
	await user.click(
		screen.getByRole("button", { name: "Open player for First Light" }),
	);
	expect(await screen.findByText("Now playing")).toBeTruthy();
	expect(
		within(screen.getByRole("dialog")).getByRole("alert").textContent,
	).toContain("Could not play this track");
});

test("plays and pauses a selected track", async () => {
	usePlayerStore.setState({
		track,
		status: "ready",
		url: "/audio",
		playing: false,
	});
	const play = vi.mocked(HTMLMediaElement.prototype.play);
	const pause = vi.mocked(HTMLMediaElement.prototype.pause);
	let paused = true;
	vi.spyOn(HTMLMediaElement.prototype, "paused", "get").mockImplementation(
		() => paused,
	);
	renderPlayer();
	const user = userEvent.setup();
	play.mockClear();
	await user.click(screen.getByRole("button", { name: "Play" }));
	expect(play).toHaveBeenCalledOnce();
	paused = false;
	fireEvent.playing(screen.getByLabelText("Audio player for First Light"));
	expect(screen.getByRole("button", { name: "Pause" })).toBeTruthy();
	await user.click(screen.getByRole("button", { name: "Pause" }));
	expect(pause).toHaveBeenCalledOnce();
	fireEvent.pause(screen.getByLabelText("Audio player for First Light"));
	expect(screen.getByRole("button", { name: "Play" })).toBeTruthy();
});
