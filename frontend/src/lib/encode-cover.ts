const MAX_COVER_BYTES = 5 * 1024 * 1024;

export async function encodeCover(canvas: HTMLCanvasElement): Promise<Blob> {
	const context = canvas.getContext("2d");
	if (!context)
		throw new Error("Your browser could not prepare the cropped image.");

	let fallback: typeof import("@jsquash/webp/encode.js").default | undefined;
	for (const quality of [0.9, 0.75, 0.5, 0.3]) {
		let blob: Blob | null = null;
		try {
			blob = await new Promise<Blob | null>((resolve) =>
				canvas.toBlob(resolve, "image/webp", quality),
			);
		} catch {
			// Try the bundled encoder when the browser cannot encode WebP.
		}
		if (!blob || blob.type !== "image/webp" || blob.size === 0) {
			try {
				fallback ??= (await import("@jsquash/webp/encode.js")).default;
				const pixels = context.getImageData(0, 0, canvas.width, canvas.height);
				blob = new Blob([await fallback(pixels, { quality: quality * 100 })], {
					type: "image/webp",
				});
			} catch {
				throw new Error(
					"Your browser could not create a WebP image. Try another browser or image.",
				);
			}
		}
		if (blob.size > 0 && blob.size <= MAX_COVER_BYTES) return blob;
	}
	throw new Error(
		"The cropped WebP image is larger than 5 MiB even after compression. Try a simpler image.",
	);
}
