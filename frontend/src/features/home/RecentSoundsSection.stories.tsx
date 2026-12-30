import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { StoryProviders, track } from "#/stories/fixtures";
import { RecentSoundsSection } from "./RecentSoundsSection";

const action = fn();
const meta = {
	title: "Features/Home/RecentSoundsSection",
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
const renderSection = (
	sounds: (typeof track)[],
	isPending = false,
	isError = false,
) => (
	<RecentSoundsSection
		sounds={sounds}
		isPending={isPending}
		isError={isError}
		onRetry={action}
		onSelect={action}
		onCreate={action}
	/>
);
export const Populated: Story = { render: () => renderSection([track]) };
export const Empty: Story = { render: () => renderSection([]) };
export const Loading: Story = { render: () => renderSection([], true) };
export const ErrorState: Story = {
	render: () => renderSection([], false, true),
};
