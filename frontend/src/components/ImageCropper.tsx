import { Image as ImageIcon } from "lucide-react";
import { useEffect, useState } from "react";
import Cropper, { type Area } from "react-easy-crop";
import { Button } from "#/components/ui/button";

/** Square crop with a circular guide when used for avatars. */
export function ImageCropper({
	source,
	shape,
	onCropComplete,
}: {
	source: string;
	shape: "square" | "avatar";
	onCropComplete: (area: Area) => void;
}) {
	const [crop, setCrop] = useState({ x: 0, y: 0 });
	const [zoom, setZoom] = useState(1);
	const [minZoom, setMinZoom] = useState(1);
	const [container, setContainer] = useState<HTMLDivElement | null>(null);
	const [size, setSize] = useState(0);
	useEffect(() => {
		if (!container) return;
		const observer = new ResizeObserver(([entry]) =>
			setSize(entry.contentRect.width),
		);
		observer.observe(container);
		return () => observer.disconnect();
	}, [container]);
	return (
		<div className="space-y-4">
			<div
				ref={setContainer}
				className="relative aspect-square w-full overflow-hidden rounded-xl bg-muted"
			>
				{size > 0 && (
					<Cropper
						image={source}
						crop={crop}
						zoom={zoom}
						minZoom={minZoom}
						maxZoom={Math.max(3, minZoom)}
						onMediaLoaded={({ naturalWidth, naturalHeight }) => {
							const initial =
								(0.74 * Math.max(naturalWidth, naturalHeight)) /
								Math.min(naturalWidth, naturalHeight);
							setMinZoom(initial);
							setZoom(initial);
						}}
						cropSize={{ width: size * 0.74, height: size * 0.74 }}
						showGrid={false}
						aspect={1}
						cropShape={shape === "avatar" ? "round" : "rect"}
						onCropChange={setCrop}
						onZoomChange={setZoom}
						onCropComplete={(_, pixels) => onCropComplete(pixels)}
					/>
				)}
			</div>
			<label className="flex items-center gap-3 text-sm">
				<ImageIcon
					aria-hidden="true"
					className="size-4 shrink-0 text-muted-foreground"
				/>
				<input
					aria-label="Zoom"
					className="w-full accent-primary"
					type="range"
					min={minZoom}
					max={Math.max(3, minZoom)}
					step="0.01"
					value={zoom}
					onChange={(event) => setZoom(Number(event.target.value))}
				/>
				<ImageIcon
					aria-hidden="true"
					className="size-5 shrink-0 text-muted-foreground"
				/>
			</label>
			<Button
				type="button"
				variant="ghost"
				size="sm"
				onClick={() => {
					setCrop({ x: 0, y: 0 });
					setZoom(minZoom);
				}}
			>
				Reset
			</Button>
		</div>
	);
}
