import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { StoryProviders } from "#/stories/fixtures";
import { RefreshError } from "./RefreshError";

const action = fn();
const meta = {
	title: "Features/Collections/RefreshError",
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
export const Retry: Story = {
	render: () => (
		<RefreshError subject="tracks" retrying={false} onRetry={action} />
	),
};
export const Retrying: Story = {
	render: () => <RefreshError subject="tracks" retrying onRetry={action} />,
};

export const RetryInteraction: Story = {
	render: () => (
		<RefreshError subject="tracks" retrying={false} onRetry={action} />
	),
	play: async ({ canvasElement }) => {
		await userEvent.click(
			within(canvasElement).getByRole("button", { name: "Try again" }),
		);
		await expect(action).toHaveBeenCalled();
	},
};
