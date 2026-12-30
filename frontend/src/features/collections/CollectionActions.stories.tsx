import type { Meta, StoryObj } from "@storybook/react-vite";
import { album, StoryProviders, show } from "#/stories/fixtures";
import { CollectionActions } from "./CollectionActions";

const meta = {
	title: "Features/Collections/CollectionActions",
	decorators: [
		(Story) => (
			<StoryProviders>
				<Story />
			</StoryProviders>
		),
	],
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;
export const Album: Story = {
	render: () => <CollectionActions collection={album} />,
};
export const Show: Story = {
	render: () => <CollectionActions collection={show} />,
};
