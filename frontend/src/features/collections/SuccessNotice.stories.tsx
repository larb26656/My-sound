import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { StoryProviders } from "#/stories/fixtures";
import { SuccessNotice } from "./SuccessNotice";

const action = fn();
const meta = {
	title: "Features/Collections/SuccessNotice",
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
export const Default: Story = {
	render: () => <SuccessNotice message="Album updated." onDismiss={action} />,
};

export const Dismiss: Story = {
	render: () => <SuccessNotice message="Album updated." onDismiss={action} />,
	play: async ({ canvasElement }) => {
		await userEvent.click(
			within(canvasElement).getByRole("button", { name: "Dismiss" }),
		);
		await expect(action).toHaveBeenCalled();
	},
};
