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
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { trackKeys } from "#/lib/query-keys";
import { usePlayerStore } from "#/stores/player";
import { Player } from "./Player";

vi.mock("./GradientASCII", () => ({
	default: () => <div data-testid="gradient-ascii" />,
}));

const track = { id: "track-1", title: "First Light", artist: "Aster" };
const station = {
	id: "radio-1",
	name: "Jazz FM",
	stream_url: "https://example.com/live",
	created_at: "2026-01-01T00:00:00Z",
};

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
	});
	window.history.replaceState({}, "", "/");
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

function renderPlayer() {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false, staleTime: Infinity } },
	});
	client.setQueryData(trackKeys.detail(track.id), track);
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
	expect(screen.getByRole("alert").textContent).toContain(
		"Could not play this radio station",
	);
	await user.click(screen.getByRole("button", { name: "Try again" }));
	expect(screen.queryByRole("alert")).toBeNull();
	expect(screen.getByRole("button", { name: "Pause" })).toBeTruthy();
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
	expect(screen.queryByTestId("gradient-ascii")).toBeNull();
	play.mockClear();
	await user.click(screen.getByRole("button", { name: "Play" }));
	expect(play).toHaveBeenCalledOnce();
	paused = false;
	fireEvent.playing(screen.getByLabelText("Audio player for First Light"));
	expect(screen.getByTestId("gradient-ascii")).toBeTruthy();
	await user.click(screen.getByRole("button", { name: "Pause" }));
	expect(pause).toHaveBeenCalledOnce();
	fireEvent.pause(screen.getByLabelText("Audio player for First Light"));
	expect(screen.queryByTestId("gradient-ascii")).toBeNull();
});
