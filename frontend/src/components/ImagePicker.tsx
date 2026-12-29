import { ImagePlus } from "lucide-react";
import { useEffect, useId, useRef, useState } from "react";
import Cropper, { type Area } from "react-easy-crop";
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
}: {
	onChange: (file: File) => void;
	file?: File;
	imageURL?: string | null;
	shape?: "square" | "avatar";
	label?: string;
	disabled?: boolean;
	compact?: boolean;
}) {
	const id = useId();
	const fileInputRef = useRef<HTMLInputElement>(null);
	const [preview, setPreview] = useState<string>();
	const [dragging, setDragging] = useState(false);
	const [source, setSource] = useState<string>();
	const [crop, setCrop] = useState({ x: 0, y: 0 });
	const [cropFraction, setCropFraction] = useState(0.9);
	const [containerSize, setContainerSize] = useState(0);
	const [cropContainer, setCropContainer] = useState<HTMLDivElement | null>(
		null,
	);
	const resizeStart = useRef<{ x: number; y: number; fraction: number } | null>(
		null,
	);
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

	useEffect(() => {
		if (!source || !cropContainer) return;
		const observer = new ResizeObserver(([entry]) =>
			setContainerSize(entry.contentRect.width),
		);
		observer.observe(cropContainer);
		return () => observer.disconnect();
	}, [source, cropContainer]);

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
		setCrop({ x: 0, y: 0 });
		setCropFraction(0.9);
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
			{compact ? (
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
							Drag the image to reposition it. Drag the corner to resize the
							crop.
						</DialogDescription>
					</DialogHeader>
					<div
						ref={setCropContainer}
						className="relative aspect-square w-full overflow-hidden rounded-xl bg-black"
					>
						{source && containerSize > 0 && (
							<Cropper
								image={source}
								crop={crop}
								zoom={1}
								aspect={1}
								cropShape={shape === "avatar" ? "round" : "rect"}
								cropSize={{
									width: containerSize * cropFraction,
									height: containerSize * cropFraction,
								}}
								onCropChange={setCrop}
								onCropComplete={(_, pixels) => setArea(pixels)}
							/>
						)}
						<div
							className="pointer-events-none absolute left-1/2 top-1/2 z-10 -translate-x-1/2 -translate-y-1/2"
							style={{
								width: `${cropFraction * 100}%`,
								height: `${cropFraction * 100}%`,
							}}
						>
							<button
								type="button"
								aria-label="Resize crop area"
								aria-describedby={`${id}-resize-help`}
								className="pointer-events-auto absolute -right-3 -bottom-3 size-6 touch-none cursor-nwse-resize rounded-full border-2 border-white bg-primary shadow-md focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white"
								onPointerDown={(event) => {
									event.preventDefault();
									event.currentTarget.setPointerCapture(event.pointerId);
									resizeStart.current = {
										x: event.clientX,
										y: event.clientY,
										fraction: cropFraction,
									};
								}}
								onPointerMove={(event) => {
									if (!resizeStart.current || !containerSize) return;
									const delta =
										(event.clientX -
											resizeStart.current.x +
											(event.clientY - resizeStart.current.y)) /
										containerSize;
									setCropFraction(
										Math.max(
											0.3,
											Math.min(0.9, resizeStart.current.fraction + delta),
										),
									);
								}}
								onPointerUp={() => {
									resizeStart.current = null;
								}}
								onPointerCancel={() => {
									resizeStart.current = null;
								}}
								onKeyDown={(event) => {
									if (
										[
											"ArrowRight",
											"ArrowDown",
											"ArrowLeft",
											"ArrowUp",
										].includes(event.key)
									) {
										event.preventDefault();
										const delta =
											event.key === "ArrowRight" || event.key === "ArrowDown"
												? 0.05
												: -0.05;
										setCropFraction((value) =>
											Math.max(0.3, Math.min(0.9, value + delta)),
										);
									}
								}}
							/>
						</div>
					</div>
					<p id={`${id}-resize-help`} className="text-xs text-muted-foreground">
						Use arrow keys on the corner to resize the crop.
					</p>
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
