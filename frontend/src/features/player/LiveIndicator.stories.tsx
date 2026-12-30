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
