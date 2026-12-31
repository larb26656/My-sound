import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { cover, StoryProviders, track } from "#/stories/fixtures";
import { TrackRow } from "./TrackRow";

const action = fn();
const meta = {
	title: "Features/Tracks/TrackRow",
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
export const Default: Story = {
	render: () => (
		<ul>
			<TrackRow
				track={{ ...track, display_cover_url: cover }}
				detail="Album · Night Drive"
			>
				<button type="button" onClick={action}>
					Select
				</button>
			</TrackRow>
		</ul>
	),
};
export const Fallback: Story = {
	render: () => (
		<ul>
			<TrackRow track={track}>{null}</TrackRow>
		</ul>
	),
};

export const Loading: Story = {
	render: () => (
		<ul>
			<TrackRow.Skeleton />
		</ul>
	),
};
