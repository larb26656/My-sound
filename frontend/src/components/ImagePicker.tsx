import { ImagePlus } from "lucide-react";
import { type ReactNode, useEffect, useId, useRef, useState } from "react";
import type { Area } from "react-easy-crop";
import { ImageCropper } from "#/components/ImageCropper";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { encodeCover } from "#/lib/encode-cover";

export function ImagePicker({
	onChange,
	file,
	imageURL,
	shape = "square",
	label = "Image",
	disabled = false,
	compact = false,
	allowCrop = true,
	renderTrigger,
}: {
	onChange: (file: File) => void;
	file?: File;
	imageURL?: string | null;
	shape?: "square" | "avatar";
	label?: string;
	disabled?: boolean;
	compact?: boolean;
	allowCrop?: boolean;
	renderTrigger?: (open: () => void) => ReactNode;
}) {
	const id = useId();
	const fileInputRef = useRef<HTMLInputElement>(null);
	const [preview, setPreview] = useState<string>();
	const [dragging, setDragging] = useState(false);
	const [source, setSource] = useState<string>();
	const [area, setArea] = useState<Area>();
	const [error, setError] = useState<string>();
	useEffect(
		() => () => {
			if (source) URL.revokeObjectURL(source);
		},
		[source],
	);
	useEffect(() => {
		if (!file) {
			setPreview(undefined);
			return;
		}
		const url = URL.createObjectURL(file);
		setPreview(url);
		return () => URL.revokeObjectURL(url);
	}, [file]);

	function selectFile(selected?: File) {
		if (!selected || disabled) return;
		if (
			!["image/jpeg", "image/png", "image/webp"].includes(selected.type) ||
			selected.size > 30 * 1024 * 1024
		) {
			setError("Choose a JPEG, PNG, or WebP under 30 MiB");
			return;
		}
		setError(undefined);
		if (!allowCrop) {
			onChange(selected);
			return;
		}
		setArea(undefined);
		setSource(URL.createObjectURL(selected));
	}

	async function confirm() {
		if (!source || !area) return;
		try {
			const image = new Image();
			image.src = source;
			await image.decode();
			const canvas = document.createElement("canvas");
			canvas.width = canvas.height = Math.min(
				1024,
				Math.floor(Math.min(area.width, area.height)),
			);
			const context = canvas.getContext("2d");
			if (!context || !canvas.width) throw new Error("Could not crop image");
			context.drawImage(
				image,
				area.x,
				area.y,
				area.width,
				area.height,
				0,
				0,
				canvas.width,
				canvas.height,
			);
			const blob = await encodeCover(canvas);
			onChange(new File([blob], "image.webp", { type: "image/webp" }));
			setSource(undefined);
			setError(undefined);
		} catch (caught) {
			setError(
				caught instanceof Error ? caught.message : "Could not crop image",
			);
		}
	}
	return (
		<div className="space-y-3">
			{renderTrigger ? (
				<>
					{renderTrigger(() => fileInputRef.current?.click())}
					<input
						ref={fileInputRef}
						type="file"
						className="sr-only"
						accept="image/jpeg,image/png,image/webp"
						disabled={disabled}
						tabIndex={-1}
						onChange={(event) => {
							selectFile(event.currentTarget.files?.[0]);
							event.currentTarget.value = "";
						}}
					/>
				</>
			) : compact ? (
				<>
					<Button
						type="button"
						variant="secondary"
						className="w-full"
						disabled={disabled}
						onClick={() => fileInputRef.current?.click()}
					>
						Choose image
					</Button>
					<input
						ref={fileInputRef}
						type="file"
						className="sr-only"
						accept="image/jpeg,image/png,image/webp"
						disabled={disabled}
						tabIndex={-1}
						onChange={(event) => {
							selectFile(event.currentTarget.files?.[0]);
							event.currentTarget.value = "";
						}}
					/>
				</>
			) : (
				<>
					<p className="text-sm font-medium">{label} (optional)</p>
					<label
						htmlFor={id}
						onDragOver={(event) => {
							event.preventDefault();
							if (!disabled) setDragging(true);
						}}
						onDragLeave={(event) => {
							if (
								!event.currentTarget.contains(
									event.relatedTarget as Node | null,
								)
							)
								setDragging(false);
						}}
						onDrop={(event) => {
							event.preventDefault();
							setDragging(false);
							selectFile(event.dataTransfer.files[0]);
						}}
						className={`group relative flex aspect-square w-44 max-w-full cursor-pointer flex-col items-center justify-center overflow-hidden ${shape === "avatar" ? "rounded-full" : "rounded-2xl"} border border-dashed text-center transition-colors focus-within:ring-3 focus-within:ring-ring/50 ${dragging ? "border-primary bg-primary/15" : "border-muted-foreground/40 bg-muted/40 hover:border-primary hover:bg-muted"} ${disabled ? "pointer-events-none opacity-50" : ""}`}
					>
						{(preview || imageURL) && (
							<img
								src={preview || imageURL || undefined}
								alt=""
								className="absolute inset-0 size-full object-cover"
							/>
						)}
						<span
							className={`relative flex size-full flex-col items-center justify-center gap-2 p-3 ${preview || imageURL ? "bg-black/55 text-white" : "text-foreground"}`}
						>
							<ImagePlus aria-hidden="true" className="size-7" />
							<span className="text-sm font-medium">
								{preview || imageURL
									? `Change ${label.toLowerCase()}`
									: `Add ${label.toLowerCase()}`}
							</span>
							<span
								className={`text-xs ${preview || imageURL ? "text-white/80" : "text-muted-foreground"}`}
							>
								Click or drop an image
							</span>
						</span>
						<input
							id={id}
							type="file"
							className="sr-only"
							accept="image/jpeg,image/png,image/webp"
							disabled={disabled}
							onChange={(event) => {
								selectFile(event.currentTarget.files?.[0]);
								event.currentTarget.value = "";
							}}
						/>
					</label>
					<p className="text-xs text-muted-foreground">
						JPEG, PNG or WebP, up to 30 MiB
					</p>
				</>
			)}
			<Dialog
				open={Boolean(source)}
				onOpenChange={(open) => {
					if (!open) {
						setSource(undefined);
						setError(undefined);
					}
				}}
			>
				<DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
					<DialogHeader>
						<DialogTitle>Crop {label.toLowerCase()}</DialogTitle>
						<DialogDescription>
							Drag the image to reposition it. Use the slider to zoom.
						</DialogDescription>
					</DialogHeader>
					{source && (
						<ImageCropper
							key={source}
							source={source}
							shape={shape}
							onCropComplete={setArea}
						/>
					)}
					{error && (
						<p role="alert" className="text-sm text-destructive">
							{error}
						</p>
					)}
					<DialogFooter>
						<Button
							type="button"
							variant="outline"
							onClick={() => setSource(undefined)}
						>
							Cancel
						</Button>
						<Button
							type="button"
							disabled={!area}
							onClick={() => void confirm()}
						>
							Use image
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>
			{error && !source && (
				<p role="alert" className="text-sm text-destructive">
					{error}
				</p>
			)}
		</div>
	);
}
