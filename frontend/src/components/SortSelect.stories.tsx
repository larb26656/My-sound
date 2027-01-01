import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { expect, userEvent, within } from "storybook/test";
import { SortSelect } from "./SortSelect";

const options = [
	{ value: "desc", label: "Newest first" },
	{ value: "asc", label: "Oldest first" },
] as const;

function Sort({ disabled = false }: { disabled?: boolean }) {
	const [value, setValue] = useState<(typeof options)[number]["value"]>("desc");
	return (
		<SortSelect
			label="Sort entries"
			value={value}
			options={options}
			disabled={disabled}
			onChange={setValue}
		/>
	);
}

const meta = {
	title: "Components/SortSelect",
	decorators: [
		(Story) => (
			<div className="flex justify-end p-4">
				<Story />
			</div>
		),
	],
} satisfies Meta;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { render: () => <Sort /> };
export const Disabled: Story = { render: () => <Sort disabled /> };
export const ChangeDirection: Story = {
	render: () => <Sort />,
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(
			canvas.getByRole("combobox", { name: "Sort entries" }),
		);
		await userEvent.click(
			within(document.body).getByRole("option", { name: "Oldest first" }),
		);
		await expect(
			canvas.getByRole("combobox", { name: "Sort entries" }),
		).toHaveTextContent("Oldest first");
	},
};
