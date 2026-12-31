import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { StoryProviders } from "#/stories/fixtures";
import { CollectionSection } from "./CollectionSection";
import { RadioSection } from "./RadioSection";

const meta = {
	title: "Features/Home/Loading sections",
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
export const Radio: Story = {
	render: () => (
		<RadioSection
			stations={[]}
			isPending
			isError={false}
			onRetry={fn()}
			onPlay={fn()}
			onCreate={fn()}
		/>
	),
};
export const Collections: Story = {
	render: () => (
		<CollectionSection
			collections={[]}
			isPending
			isError={false}
			onRetry={fn()}
		/>
	),
};
