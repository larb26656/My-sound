import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import type { Area } from "react-easy-crop";
import { ImageCropper } from "./ImageCropper";

const meta = {
	title: "Components/ImageCropper",
	component: ImageCropper,
	args: {
		source: "/pwa-512.png",
		shape: "square",
		onCropComplete: () => {},
	},
} satisfies Meta<typeof ImageCropper>;

export default meta;
type Story = StoryObj<typeof meta>;

function CropPreview(args: React.ComponentProps<typeof ImageCropper>) {
	const [area, setArea] = useState<Area>();
	return (
		<div className="w-96 max-w-[calc(100vw-2rem)] space-y-4">
			<ImageCropper {...args} onCropComplete={setArea} />
			<p className="text-xs text-muted-foreground">
				Crop area in pixels: {area ? JSON.stringify(area) : "Loading…"}
			</p>
		</div>
	);
}

export const Square: Story = {
	render: (args) => <CropPreview {...args} />,
};

export const Circle: Story = {
	args: { shape: "avatar" },
	render: (args) => <CropPreview {...args} />,
};
