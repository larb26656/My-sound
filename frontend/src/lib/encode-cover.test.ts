// @vitest-environment jsdom
import { describe, expect, it, vi } from "vitest";
import { encodeCover } from "./encode-cover";

const encode = vi.hoisted(() => vi.fn());
vi.mock("@jsquash/webp/encode.js", () => ({ default: encode }));

function canvasWith(toBlob: HTMLCanvasElement["toBlob"]) {
	return {
		width: 100,
		height: 100,
		toBlob,
		getContext: () => ({
			getImageData: () => ({
				data: new Uint8ClampedArray(4),
				width: 1,
				height: 1,
			}),
		}),
	} as unknown as HTMLCanvasElement;
}

describe("encodeCover", () => {
	it("uses the fallback encoder when the browser returns PNG", async () => {
		encode.mockResolvedValueOnce(new Uint8Array([1, 2, 3]).buffer);
		const canvas = canvasWith((callback) =>
			callback(new Blob(["png"], { type: "image/png" })),
		);
		const result = await encodeCover(canvas);
		expect(result.type).toBe("image/webp");
		expect(result.size).toBe(3);
	});

	it("reduces quality when the encoded image exceeds the limit", async () => {
		const toBlob = vi
			.fn()
			.mockImplementationOnce((callback) =>
				callback(
					new Blob([new Uint8Array(5 * 1024 * 1024 + 1)], {
						type: "image/webp",
					}),
				),
			)
			.mockImplementationOnce((callback) =>
				callback(new Blob(["small"], { type: "image/webp" })),
			);
		expect((await encodeCover(canvasWith(toBlob))).size).toBe(5);
		expect(toBlob).toHaveBeenCalledTimes(2);
	});

	it("reports an encoding failure separately from a size failure", async () => {
		encode.mockRejectedValueOnce(new Error("encoder failed"));
		const canvas = canvasWith((callback) => callback(null));
		await expect(encodeCover(canvas)).rejects.toThrow(
			"could not create a WebP image",
		);
	});
});
