import type { Meta, StoryObj } from "@storybook/react-vite";
import { cover, playlist, StoryProviders } from "#/stories/fixtures";
import { PlaylistRow } from "./PlaylistRow";

const meta = {
	title: "Features/Home/PlaylistRow",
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
export const PlaylistRows: Story = {
	render: () => (
		<ul>
			<PlaylistRow playlist={{ ...playlist, cover_url: cover }} />
			<PlaylistRow
				playlist={{
					...playlist,
					id: undefined,
					name: "A playlist with a very long name and no link",
				}}
			/>
		</ul>
	),
};

export const Loading: Story = {
	render: () => (
		<ul>
			<PlaylistRow.Skeleton />
		</ul>
	),
};
