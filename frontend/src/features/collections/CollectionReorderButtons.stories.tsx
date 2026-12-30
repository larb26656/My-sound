import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { StoryProviders } from "#/stories/fixtures";
import { CollectionReorderButtons } from "./CollectionReorderButtons";

const action = fn();
const meta = {
	title: "Features/Collections/CollectionReorderButtons",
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
export const Positions: Story = {
	render: () => (
		<div className="flex gap-5">
			{[0, 1, 2].map((index) => (
				<CollectionReorderButtons
					key={index}
					trackId={`${index}`}
					title={`Track ${index + 1}`}
					index={index}
					count={3}
					busy={false}
					onMove={action}
				/>
			))}
			<CollectionReorderButtons
				trackId="busy"
				title="Busy"
				index={1}
				count={3}
				busy
				onMove={action}
			/>
		</div>
	),
};

export const MoveMiddle: Story = {
	render: () => (
		<CollectionReorderButtons
			trackId="track-1"
			title="Song"
			index={1}
			count={3}
			busy={false}
			onMove={action}
		/>
	),
	play: async ({ canvasElement }) => {
		const button = within(canvasElement).getByRole("button", {
			name: "Move Song up",
		});
		await userEvent.click(button);
		await expect(action).toHaveBeenCalledWith(-1);
		await expect(button).toHaveFocus();
	},
};
