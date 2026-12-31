import type { Meta, StoryObj } from "@storybook/react-vite";
import { album, cover, StoryProviders, show } from "#/stories/fixtures";
import { CollectionDetail } from "./CollectionDetail";

const meta = {
	title: "Features/Collections/CollectionDetail",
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
		<CollectionDetail
			collection={{ ...album, cover_url: cover }}
			actions={<button type="button">Edit album</button>}
		/>
	),
};
export const ShowWithoutDescription: Story = {
	render: () => (
		<CollectionDetail collection={{ ...show, description: null }} />
	),
};

export const Loading: Story = { render: () => <CollectionDetail.Skeleton /> };
