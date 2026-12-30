// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { PlaylistDetail } from "./PlaylistDetail";

afterEach(cleanup);

test("shows playlist tracks and passes playback actions to the caller", async () => {
	const play = vi.fn();
	const shuffle = vi.fn();
	const select = vi.fn();
	const track = { id: "track-1", title: "First Light", artist: "Aster" };
	render(
		<PlaylistDetail
			playlist={{ id: "playlist-1", name: "Morning mix" }}
			tracks={[track]}
			onPlay={play}
			onShuffle={shuffle}
			onSelectTrack={select}
		/>,
	);
	const user = userEvent.setup();
	expect(screen.getByRole("heading", { name: "Morning mix" })).toBeTruthy();
	expect(screen.getByText("1 sound")).toBeTruthy();
	await user.click(screen.getByRole("button", { name: /^Play$/ }));
	await user.click(screen.getByRole("button", { name: "Shuffle" }));
	await user.click(screen.getByRole("button", { name: "Play First Light" }));
	expect(play).toHaveBeenCalledOnce();
	expect(shuffle).toHaveBeenCalledOnce();
	expect(select).toHaveBeenCalledWith(track);
});
