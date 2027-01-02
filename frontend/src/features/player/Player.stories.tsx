import type { Meta, StoryObj } from "@storybook/react-vite";
import { useEffect, useState } from "react";
import { expect, userEvent, within } from "storybook/test";
import { usePlayerStore } from "#/stores/player";
import { StoryProviders, station, track } from "#/stories/fixtures";
import { MockApi } from "#/stories/MockApi";
import { Player } from "./Player";

type State = "idle" | "paused" | "playing" | "loading" | "error" | "live";
function PlayerHarness({ state }: { state: State }) {
	const [restore] = useState(() => {
		const prototype = HTMLMediaElement.prototype;
		const play = prototype.play,
			pause = prototype.pause,
			load = prototype.load;
		const currentTimeDescriptor = Object.getOwnPropertyDescriptor(
			prototype,
			"currentTime",
		);
		let mediaTime = 45;
		Object.defineProperty(prototype, "currentTime", {
			configurable: true,
			get: () => mediaTime,
			set: function (value: number) {
				mediaTime = value;
				this.dispatchEvent(new Event("timeupdate"));
			},
		});
		const srcDescriptor = Object.getOwnPropertyDescriptor(prototype, "src");
		const setAttribute = prototype.setAttribute;
		const removeAttribute = prototype.removeAttribute;
		let fakeSrc = "";
		Object.defineProperty(prototype, "src", {
			configurable: true,
			get: () => fakeSrc,
			set: (value: string) => {
				fakeSrc = value;
			},
		});
		prototype.setAttribute = function (name, value) {
			if (name === "src") fakeSrc = value;
			else setAttribute.call(this, name, value);
		};
		prototype.removeAttribute = function (name) {
			if (name === "src") fakeSrc = "";
			else removeAttribute.call(this, name);
		};
		const pausedDescriptor = Object.getOwnPropertyDescriptor(
			prototype,
			"paused",
		);
		let paused = state !== "playing" && state !== "live";
		let initialPlay = true;
		Object.defineProperty(prototype, "paused", {
			configurable: true,
			get: () => paused,
		});
		prototype.play = async function () {
			if (initialPlay && state === "paused") {
				initialPlay = false;
				return;
			}
			initialPlay = false;
			paused = false;
			this.dispatchEvent(new Event("playing"));
		};
		prototype.pause = function () {
			paused = true;
			this.dispatchEvent(new Event("pause"));
		};
		prototype.load = () => {};
		usePlayerStore.setState({
			track: state === "idle" || state === "live" ? null : track,
			radioStation:
				state === "live" ? { id: station.id, name: station.name } : null,
			radioConnection: state === "live" ? 1 : null,
			url:
				state === "paused" || state === "playing" || state === "live"
					? "data:audio/wav;base64,"
					: null,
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
			if (currentTimeDescriptor)
				Object.defineProperty(prototype, "currentTime", currentTimeDescriptor);
			if (srcDescriptor) Object.defineProperty(prototype, "src", srcDescriptor);
			prototype.setAttribute = setAttribute;
			prototype.removeAttribute = removeAttribute;
			prototype.play = play;
			prototype.pause = pause;
			prototype.load = load;
			if (pausedDescriptor)
				Object.defineProperty(prototype, "paused", pausedDescriptor);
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
	title: "Features/Player/Player",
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

export const ExpandedAndSeek: Story = {
	render: () => <PlayerHarness state="paused" />,
	play: async () => {
		const page = within(document.body);
		await userEvent.click(
			await page.findByRole("button", { name: /Open player/ }),
		);
		const slider = await page.findByRole("slider", { name: "Seek" });
		await expect(slider).toBeVisible();
		await userEvent.click(slider);
		await userEvent.keyboard("{ArrowRight}");
		await expect(document.querySelector("audio")?.currentTime).toBeGreaterThan(
			0,
		);
		await userEvent.click(page.getByRole("button", { name: "Close player" }));
	},
};
export const PlaybackToggle: Story = {
	render: () => <PlayerHarness state="paused" />,
	play: async () => {
		const page = within(document.body);
		await userEvent.click(await page.findByRole("button", { name: "Play" }));
		await expect(
			await page.findByRole("button", { name: "Pause" }),
		).toBeVisible();
		await userEvent.click(page.getByRole("button", { name: "Pause" }));
	},
};

export const RetryPlayback: Story = {
	render: () => <PlayerHarness state="error" />,
	play: async () => {
		const page = within(document.body);
		await userEvent.click(
			await page.findByRole("button", { name: "Try again" }),
		);
		await expect(
			await page.findByRole("button", { name: "Pause" }),
		).toBeVisible();
	},
};

export const TranscriptPreview: Story = {
	render: () => <PlayerHarness state="paused" />,
	play: async () => {
		const page = within(document.body);
		await userEvent.click(
			await page.findByRole("button", { name: /Open player/ }),
		);
		await page.findByRole("region", { name: "Transcript" });
	},
};
