import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { CoverPicker } from "./CoverPicker";
import { ImagePickerV2, type ImagePickerV2Props } from "./ImagePickerV2";

const meta = {
	title: "Components/ImagePickerV2",
	component: ImagePickerV2,
	args: { onChange: () => {} },
} satisfies Meta<typeof ImagePickerV2>;
export default meta;
type Story = StoryObj<typeof meta>;
function ControlledPicker({
	initialImage,
	cover = false,
	...props
}: ImagePickerV2Props & { initialImage?: string; cover?: boolean }) {
	const [file, setFile] = useState<File>();
	const [url, setUrl] = useState(initialImage);
	const shared = {
		...props,
		file,
		imageURL: url,
		onChange: setFile,
		onRemove: () => {
			setFile(undefined);
			setUrl(undefined);
		},
	};
	return (
		<div className="w-80 max-w-full">
			{cover ? <CoverPicker {...shared} /> : <ImagePickerV2 {...shared} />}
		</div>
	);
}
export const SquareEmpty: Story = {
	render: (args) => <ControlledPicker {...args} />,
};
export const SquareWithImage: Story = {
	render: (args) => <ControlledPicker {...args} initialImage="/pwa-512.png" />,
};
export const CircleEmpty: Story = {
	args: { shape: "circle", label: "Profile image" },
	render: (args) => <ControlledPicker {...args} />,
};
export const CircleWithImage: Story = {
	args: { shape: "circle", label: "Profile image" },
	render: (args) => <ControlledPicker {...args} initialImage="/pwa-512.png" />,
};
export const Cover: Story = {
	render: (args) => <ControlledPicker {...args} cover />,
};
export const Disabled: Story = {
	args: { disabled: true },
	render: (args) => <ControlledPicker {...args} initialImage="/pwa-512.png" />,
};

export const WithoutCrop: Story = {
	args: { allowCrop: false },
	render: (args) => <ControlledPicker {...args} />,
};
