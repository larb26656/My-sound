import { ImagePickerV2, type ImagePickerV2Props } from "./ImagePickerV2";

/** Square cover picker; the parent owns its value. */
export function CoverPicker(
	props: Omit<ImagePickerV2Props, "shape" | "allowCrop">,
) {
	return (
		<ImagePickerV2
			{...props}
			label={props.label ?? "Cover image"}
			shape="square"
			allowCrop
		/>
	);
}
