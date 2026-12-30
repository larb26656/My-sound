import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { StoryProviders, track } from "#/stories/fixtures";
import { TrackListItem } from "./TrackListItem";

const action = fn();
const meta = {
	title: "Features/Tracks/TrackListItem",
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
const item = (itemTrack: typeof track) => (
	<ul>
		<TrackListItem
			track={itemTrack}
			onPlay={action}
			onEdit={action}
			onDelete={action}
			onAddToPlaylist={action}
		/>
	</ul>
);
export const Default: Story = { render: () => item(track) };
export const MissingId: Story = {
	render: () => item({ ...track, id: undefined }),
};
export const Mobile: Story = {
	parameters: { viewport: { defaultViewport: "mobile1" } },
	render: () => item(track),
};

export const PlayTrack: Story = {
	render: () => item(track),
	play: async ({ canvasElement }) => {
		await userEvent.click(
			within(canvasElement).getByRole("button", { name: "Play Midnight City" }),
		);
		await expect(action).toHaveBeenCalledWith(track);
	},
};
