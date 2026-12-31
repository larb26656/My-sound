import type { Meta, StoryObj } from "@storybook/react-vite";
import { album, cover, StoryProviders, show } from "#/stories/fixtures";
import { CollectionRow } from "./CollectionRow";

const meta = {
	title: "Features/Collections/CollectionRow",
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
export const AlbumAndShow: Story = {
	render: () => (
		<ul>
			<CollectionRow collection={{ ...album, cover_url: cover }} />
			<CollectionRow
				collection={{
					...show,
					name: "A very long show title that should truncate gracefully in a narrow row",
				}}
			/>
		</ul>
	),
};

export const Loading: Story = {
	render: () => (
		<ul>
			<CollectionRow.Skeleton />
		</ul>
	),
};
