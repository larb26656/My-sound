import { ImagePlus } from "lucide-react";
import { useEffect, useState } from "react";
import { ImagePicker } from "#/components/ImagePicker";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import { cn } from "#/lib/utils";

export type ImagePickerV2Props = {
	label?: string;
	shape?: "square" | "circle";
	file?: File;
	imageURL?: string | null;
	onChange: (file: File) => void;
	onRemove?: () => void;
	disabled?: boolean;
	allowCrop?: boolean;
};

/** The parent owns the selected file and removal state. */
export function ImagePickerV2({
	label = "Image",
	shape = "square",
	file,
	imageURL,
	onChange,
	onRemove,
	disabled = false,
	allowCrop = true,
}: ImagePickerV2Props) {
	const [preview, setPreview] = useState<string>();
	const [failedSource, setFailedSource] = useState<string | null>();
	useEffect(() => {
		if (!file) {
			setPreview(undefined);
			return;
		}
		const url = URL.createObjectURL(file);
		setPreview(url);
		return () => URL.revokeObjectURL(url);
	}, [file]);
	const source = file ? preview : imageURL;
	const hasImage = !!source && source !== failedSource;
	return (
		<ImagePicker
			label={label}
			shape={shape === "circle" ? "avatar" : "square"}
			disabled={disabled}
			allowCrop={allowCrop}
			onChange={onChange}
			renderTrigger={(openFileDialog) => (
				<div className="space-y-3">
					<div className="flex justify-center">
						<DropdownMenu>
							<DropdownMenuTrigger
								render={
									<button
										type="button"
										aria-label={`${hasImage ? "Change" : "Add"} ${label.toLowerCase()}`}
										disabled={disabled}
										className={cn(
											"group relative size-40 max-w-full cursor-pointer focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring disabled:opacity-50",
											shape === "circle" ? "rounded-full" : "rounded-2xl",
										)}
									/>
								}
							>
								<span
									className={cn(
										"relative flex size-full items-center justify-center overflow-hidden bg-muted text-muted-foreground",
										shape === "circle" ? "rounded-full" : "rounded-2xl",
									)}
								>
									{hasImage ? (
										<img
											src={source}
											alt=""
											className={cn(
												"size-full",
												allowCrop ? "object-cover" : "object-contain",
											)}
											onError={() => setFailedSource(source)}
										/>
									) : (
										<ImagePlus className="size-8" />
									)}
									<span className="absolute inset-0 flex items-center justify-center bg-black/55 text-xs font-semibold text-white opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100">
										{hasImage ? "Change image" : "Add image"}
									</span>
								</span>
							</DropdownMenuTrigger>
							<DropdownMenuContent align="center" className="w-44">
								<DropdownMenuItem onClick={openFileDialog}>
									{hasImage ? "Change image" : "Upload image"}
								</DropdownMenuItem>
								{hasImage && onRemove && (
									<DropdownMenuItem variant="destructive" onClick={onRemove}>
										Remove image
									</DropdownMenuItem>
								)}
							</DropdownMenuContent>
						</DropdownMenu>
					</div>
					<p className="text-center text-xs text-muted-foreground">
						{hasImage
							? "Click the image to change it"
							: "Click the image to add one"}
						<br />
						JPEG, PNG or WebP · up to 30 MiB
					</p>
				</div>
			)}
		/>
	);
}
