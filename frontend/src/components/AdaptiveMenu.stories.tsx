import type { Meta, StoryObj } from "@storybook/react-vite";
import { Pencil, Trash2 } from "lucide-react";
import { fn } from "storybook/test";
import { AdaptiveMenu } from "./AdaptiveMenu";

const meta = {
	title: "Components/AdaptiveMenu",
	component: AdaptiveMenu,
	args: {
		label: "Item options",
		title: "Item options",
		actions: [
			{ label: "Edit item", icon: Pencil, onSelect: fn() },
			{ label: "Delete item", icon: Trash2, onSelect: fn(), destructive: true },
		],
	},
	decorators: [
		(Story) => (
			<div className="p-8">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof AdaptiveMenu>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Desktop: Story = {};
export const Mobile: Story = {
	parameters: { viewport: { defaultViewport: "mobile1" } },
};
export const Disabled: Story = { args: { disabled: true } };
