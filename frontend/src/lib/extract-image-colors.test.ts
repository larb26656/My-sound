// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest";
import { extractImageColors } from "./extract-image-colors";

afterEach(() => {
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});
function mockImage(pixels: number[], fail = false) {
	class MockImage {
		crossOrigin = "";
		naturalWidth = 4;
		naturalHeight = 1;
		onload: (() => void) | null = null;
		onerror: (() => void) | null = null;
		set src(_value: string) {
			if (fail) this.onerror?.();
			else this.onload?.();
		}
	}
	vi.stubGlobal("Image", MockImage);
	const drawImage = vi.fn();
	vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue({
		drawImage,
		getImageData: () => ({ data: new Uint8ClampedArray(pixels) }),
	} as unknown as CanvasRenderingContext2D);
	return drawImage;
}
describe("extractImageColors", () => {
	it("returns dominant color buckets ordered by coverage and respects the limit", async () => {
		const draw = mockImage([
			255, 0, 0, 255, 245, 0, 0, 255, 0, 0, 255, 255, 0, 255, 0, 0,
		]);
		await expect(extractImageColors("/cover.png", 2)).resolves.toEqual([
			{ color: "#fa0000", percentage: (2 / 3) * 100 },
			{ color: "#0000ff", percentage: (1 / 3) * 100 },
		]);
		expect(draw).toHaveBeenCalledOnce();
		await expect(extractImageColors("/cover.png", 1)).resolves.toEqual([
			{ color: "#fa0000", percentage: (2 / 3) * 100 },
		]);
	});
	it("weights partially transparent pixels", async () => {
		mockImage([255, 0, 0, 128, 0, 0, 255, 255]);
		await expect(extractImageColors("/cover.png")).resolves.toEqual([
			{ color: "#0000ff", percentage: (255 / 383) * 100 },
			{ color: "#ff0000", percentage: (128 / 383) * 100 },
		]);
	});
	it("returns an empty palette for a fully transparent image", async () => {
		mockImage([255, 0, 0, 0]);
		await expect(extractImageColors("/cover.png")).resolves.toEqual([]);
	});
	it("reports image load errors and invalid limits", async () => {
		mockImage([], true);
		await expect(extractImageColors("/missing.png")).rejects.toThrow(
			"Could not load image",
		);
		await expect(extractImageColors("/cover.png", 0)).rejects.toThrow(
			RangeError,
		);
	});
});
