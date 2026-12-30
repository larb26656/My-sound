import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { StoryProviders } from "#/stories/fixtures";
import { PlaylistActions } from "./PlaylistActions";

const action = fn();
const meta = {
	title: "Features/Home/PlaylistActions",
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
		<PlaylistActions
			onEdit={action}
			onEditCover={action}
			onAddTracks={action}
		/>
	),
};
export const Mobile: Story = {
	parameters: { viewport: { defaultViewport: "mobile1" } },
	render: () => (
		<PlaylistActions
			onEdit={action}
			onEditCover={action}
			onAddTracks={action}
		/>
	),
};
