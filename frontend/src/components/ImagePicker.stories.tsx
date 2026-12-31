import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn, userEvent, within } from "storybook/test";
import { ImagePicker } from "./ImagePicker";

const meta = {
	title: "Components/ImagePicker",
	component: ImagePicker,
	args: { label: "Cover image", onChange: fn() },
} satisfies Meta<typeof ImagePicker>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Cover: Story = {};
export const CropCover: Story = {
	play: async ({ canvasElement }) => {
		const image = await fetch("/pwa-512.png").then((response) =>
			response.blob(),
		);
		await userEvent.upload(
			within(canvasElement).getByLabelText(/add cover image/i),
			new File([image], "cover.png", { type: "image/png" }),
		);
	},
};
