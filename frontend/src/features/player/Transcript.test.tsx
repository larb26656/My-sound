// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
	cleanup,
	fireEvent,
	render,
	screen,
	waitFor,
} from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { getTrackTranscript } from "#/lib/api/tracks";
import { Transcript } from "./Transcript";

vi.mock("#/lib/api/tracks", () => ({ getTrackTranscript: vi.fn() }));
afterEach(() => {
	cleanup();
	vi.resetAllMocks();
});

test("syncs timed lines, leaves gaps clear and seeks on activation", async () => {
	vi.mocked(getTrackTranscript).mockResolvedValue({
		audioBindingCurrent: true,
		segments: [
			{ id: "a", text: "First", startMs: 1000, endMs: 2000 },
			{ id: "b", text: "Untimed", startMs: null },
			{ id: "c", text: "Next", startMs: 3000 },
		],
	});
	const seek = vi.fn();
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	const view = (currentTime: number) => (
		<QueryClientProvider client={client}>
			<Transcript
				trackId="track"
				currentTime={currentTime}
				duration={5}
				seek={seek}
			/>
		</QueryClientProvider>
	);
	const { rerender } = render(view(1.5));
	await waitFor(() =>
		expect(screen.getByText("First").getAttribute("aria-current")).toBe("true"),
	);
	expect(screen.getByText("Untimed")).toHaveProperty("disabled", true);
	fireEvent.click(screen.getByText("Next"));
	expect(seek).toHaveBeenCalledWith(3);
	rerender(view(2.5));
	expect(screen.getByText("First").getAttribute("aria-current")).toBeNull();
	rerender(view(3));
	expect(screen.getByText("Next").getAttribute("aria-current")).toBe("true");
});

test("disables timing when audio binding is stale", async () => {
	vi.mocked(getTrackTranscript).mockResolvedValue({
		audioBindingCurrent: false,
		segments: [{ id: "a", text: "Old", startMs: 0 }],
	});
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<Transcript trackId="track" currentTime={1} duration={5} seek={vi.fn()} />
		</QueryClientProvider>,
	);
	await screen.findByText("Old");
	expect(screen.getByText("Old")).toHaveProperty("disabled", true);
	expect(screen.getByText("Old").getAttribute("aria-current")).toBeNull();
});
