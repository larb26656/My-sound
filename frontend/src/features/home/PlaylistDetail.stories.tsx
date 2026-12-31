import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { cover, playlist, StoryProviders, track } from "#/stories/fixtures";
import { PlaylistDetail } from "./PlaylistDetail";

const action = fn();
const meta = {
	title: "Features/Home/PlaylistDetail",
	decorators: [
		(Story) => (
			<StoryProviders>
				<div className="w-[min(90vw,600px)]">
					<Story />
				</div>
			</StoryProviders>
		),
	],
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;
export const Populated: Story = {
	render: () => (
		<PlaylistDetail
			playlist={{ ...playlist, cover_url: cover }}
			tracks={[track]}
			onPlay={action}
			onShuffle={action}
			onSelectTrack={action}
		/>
	),
};
export const Empty: Story = {
	render: () => (
		<PlaylistDetail
			playlist={playlist}
			tracks={[]}
			onPlay={action}
			onShuffle={action}
			onSelectTrack={action}
		/>
	),
};

export const PlaybackControls: Story = {
	render: () => (
		<PlaylistDetail
			playlist={playlist}
			tracks={[track]}
			onPlay={action}
			onShuffle={action}
			onSelectTrack={action}
		/>
	),
	play: async ({ canvasElement }) => {
		const c = within(canvasElement);
		await userEvent.click(c.getByRole("button", { name: "Play" }));
		await userEvent.click(c.getByRole("button", { name: "Shuffle" }));
		await userEvent.click(
			c.getByRole("button", { name: "Play Midnight City" }),
		);
		await expect(action).toHaveBeenCalledWith(track);
	},
};

export const Loading: Story = { render: () => <PlaylistDetail.Skeleton /> };
