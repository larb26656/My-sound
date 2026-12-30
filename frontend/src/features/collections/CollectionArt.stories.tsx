import type { Meta, StoryObj } from "@storybook/react-vite";
import { album, cover, StoryProviders, show } from "#/stories/fixtures";
import { CollectionArt } from "./CollectionArt";

const meta = {
	title: "Features/Collections/CollectionArt",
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
export const Album: Story = {
	render: () => (
		<CollectionArt
			collection={{ ...album, cover_url: cover }}
			className="size-40 rounded-xl"
		/>
	),
};
export const MissingAlbum: Story = {
	render: () => (
		<CollectionArt collection={album} className="size-40 rounded-xl" />
	),
};
export const MissingShow: Story = {
	render: () => (
		<CollectionArt collection={show} className="size-40 rounded-xl" />
	),
};
export const BrokenCover: Story = {
	render: () => (
		<CollectionArt
			collection={{ ...album, cover_url: "/missing-cover.png" }}
			className="size-40 rounded-xl"
		/>
	),
};
