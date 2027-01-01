import type { Meta, StoryObj } from "@storybook/react-vite";
import { StoryProviders } from "#/stories/fixtures";
import { LiveIndicator } from "./LiveIndicator";

const meta = {
	title: "Features/Player/LiveIndicator",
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
export const Default: Story = { render: () => <LiveIndicator /> };
export const OnCover: Story = {
	render: () => (
		<div className="flex flex-col gap-3">
			<div className="rounded-lg bg-[#f4e8c8] p-4">
				<LiveIndicator backgroundColor="#f4e8c8" textColor="#000000" />
			</div>
			<div className="rounded-lg bg-[#f4252d] p-4">
				<LiveIndicator backgroundColor="#f4252d" textColor="#000000" />
			</div>
		</div>
	),
};
