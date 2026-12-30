import type { Meta, StoryObj } from "@storybook/react-vite";
import { useEffect, useState } from "react";
import { Player } from "#/features/player/Player";
import { usePlayerStore } from "#/stores/player";
import { StoryProviders, station, track } from "./fixtures";
import { MockApi } from "./MockApi";

type State = "idle" | "paused" | "playing" | "loading" | "error" | "live";
function PlayerHarness({ state }: { state: State }) {
	const [restore] = useState(() => {
		const prototype = HTMLMediaElement.prototype;
		const play = prototype.play,
			pause = prototype.pause,
			load = prototype.load;
		prototype.play = async function () {
			this.dispatchEvent(new Event("playing"));
		};
		prototype.pause = function () {
			this.dispatchEvent(new Event("pause"));
		};
		prototype.load = () => {};
		usePlayerStore.setState({
			track: state === "idle" || state === "live" ? null : track,
			radioStation:
				state === "live" ? { id: station.id, name: station.name } : null,
			radioConnection: null,
			url: null,
			status:
				state === "loading"
					? "loading"
					: state === "error"
						? "error"
						: state === "idle"
							? "idle"
							: "ready",
			playing: state === "playing" || state === "live",
			currentTime: 45,
			duration: 220,
		});
		return () => {
			prototype.play = play;
			prototype.pause = pause;
			prototype.load = load;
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
		};
	});
	useEffect(() => restore, [restore]);
	return <Player />;
}
const meta = {
	title: "Features/Player",
	decorators: [
		(Story) => (
			<MockApi>
				<StoryProviders>
					<Story />
				</StoryProviders>
			</MockApi>
		),
	],
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;
export const Idle: Story = { render: () => <PlayerHarness state="idle" /> };
export const Paused: Story = { render: () => <PlayerHarness state="paused" /> };
export const Playing: Story = {
	render: () => <PlayerHarness state="playing" />,
};
export const Loading: Story = {
	render: () => <PlayerHarness state="loading" />,
};
export const PlaybackError: Story = {
	render: () => <PlayerHarness state="error" />,
};
export const LiveStation: Story = {
	render: () => <PlayerHarness state="live" />,
};
