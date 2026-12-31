import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { StoryProviders, station } from "#/stories/fixtures";
import { RadioStationRow } from "./RadioStationRow";

const action = fn();
const meta = {
	title: "Features/Radio/RadioStationRow",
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
export const NormalAndLong: Story = {
	render: () => (
		<ul>
			<RadioStationRow
				station={station}
				onPlay={action}
				onEditCover={fn()}
				onEdit={action}
				onDelete={action}
			/>
			<RadioStationRow
				station={{
					...station,
					name: "A very long station name that should truncate in a narrow row",
				}}
				onPlay={action}
				onEditCover={fn()}
				onEdit={action}
				onDelete={action}
			/>
		</ul>
	),
};

export const PlayStation: Story = {
	render: () => (
		<ul>
			<RadioStationRow
				station={station}
				onPlay={action}
				onEditCover={fn()}
				onEdit={action}
				onDelete={action}
			/>
		</ul>
	),
	play: async ({ canvasElement }) => {
		await userEvent.click(
			within(canvasElement).getByRole("button", { name: "Play Night Radio" }),
		);
		await expect(action).toHaveBeenCalledWith(station);
	},
};

export const Loading: Story = {
	render: () => (
		<ul>
			<RadioStationRow.Skeleton />
		</ul>
	),
};
