const SAMPLE_SIZE = 64;
const BUCKET_SIZE = 32;

/** Extract dominant colors and their share of all visible pixels. */
export async function extractImageColors(
	url: string,
	maxColors = 5,
): Promise<{ color: string; percentage: number }[]> {
	if (!Number.isInteger(maxColors) || maxColors < 1)
		throw new RangeError("maxColors must be a positive integer.");
	const image = new Image();
	image.crossOrigin = "anonymous";
	await new Promise<void>((resolve, reject) => {
		image.onload = () => resolve();
		image.onerror = () => reject(new Error("Could not load image."));
		image.src = url;
	});
	if (!image.naturalWidth || !image.naturalHeight)
		throw new Error("Image has no dimensions.");
	const scale = Math.min(
		1,
		SAMPLE_SIZE / Math.max(image.naturalWidth, image.naturalHeight),
	);
	const canvas = document.createElement("canvas");
	canvas.width = Math.max(1, Math.round(image.naturalWidth * scale));
	canvas.height = Math.max(1, Math.round(image.naturalHeight * scale));
	const context = canvas.getContext("2d", { willReadFrequently: true });
	if (!context) throw new Error("Could not create image canvas.");
	context.drawImage(image, 0, 0, canvas.width, canvas.height);
	const { data } = context.getImageData(0, 0, canvas.width, canvas.height);
	const buckets = new Map<
		number,
		{ weight: number; r: number; g: number; b: number }
	>();
	for (let i = 0; i < data.length; i += 4) {
		const alpha = data[i + 3] / 255;
		if (alpha === 0) continue;
		const r = data[i];
		const g = data[i + 1];
		const b = data[i + 2];
		const key =
			(Math.floor(r / BUCKET_SIZE) << 6) |
			(Math.floor(g / BUCKET_SIZE) << 3) |
			Math.floor(b / BUCKET_SIZE);
		const bucket = buckets.get(key) ?? { weight: 0, r: 0, g: 0, b: 0 };
		bucket.weight += alpha;
		bucket.r += r * alpha;
		bucket.g += g * alpha;
		bucket.b += b * alpha;
		buckets.set(key, bucket);
	}
	const totalWeight = [...buckets.values()].reduce(
		(sum, bucket) => sum + bucket.weight,
		0,
	);
	return [...buckets.values()]
		.sort((a, b) => b.weight - a.weight)
		.slice(0, maxColors)
		.map(({ r, g, b, weight }) => ({
			color: `#${[r, g, b]
				.map((value) =>
					Math.round(value / weight)
						.toString(16)
						.padStart(2, "0"),
				)
				.join("")}`,
			percentage: (weight / totalWeight) * 100,
		}));
}
