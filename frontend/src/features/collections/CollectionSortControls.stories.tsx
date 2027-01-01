import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { expect, fn, userEvent, within } from "storybook/test";
import { CollectionSortControls } from "./CollectionSortControls";
import type { CollectionSort } from "./collection-sort";

const onChange = fn();
function Sort({ disabled = false }: { disabled?: boolean }) {
	const [sort, setSort] = useState<CollectionSort>({
		by: "titleSort",
		direction: "asc",
	});
	return (
		<CollectionSortControls
			sort={sort}
			disabled={disabled}
			onChange={(value) => {
				onChange(value);
				setSort(value);
			}}
		/>
	);
}
const meta = {
	title: "Features/Collections/CollectionSortControls",
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;
export const Default: Story = { render: () => <Sort /> };
export const Disabled: Story = { render: () => <Sort disabled /> };

export const ReverseDirection: Story = {
	render: () => <Sort />,
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(
			canvas.getByRole("combobox", { name: /sort direction/i }),
		);
		await userEvent.click(
			within(document.body).getByRole("option", { name: "Z to A" }),
		);
		await expect(onChange).toHaveBeenCalledWith({
			by: "titleSort",
			direction: "desc",
		});
	},
};
