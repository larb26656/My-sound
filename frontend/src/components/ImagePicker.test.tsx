// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ImagePicker } from "./ImagePicker";

vi.mock("react-easy-crop", () => ({
	default: ({ cropShape, zoom }: { cropShape: string; zoom: number }) => (
		<div data-testid="cropper" data-shape={cropShape} data-zoom={zoom} />
	),
}));
describe("ImagePicker", () => {
	afterEach(() => {
		cleanup();
		vi.unstubAllGlobals();
	});
	it.each([
		["square", "rect"],
		["avatar", "round"],
	] as const)("opens the %s crop and adjusts zoom", async (shape, cropShape) => {
		vi.stubGlobal(
			"ResizeObserver",
			class {
				constructor(private callback: ResizeObserverCallback) {}
				observe() {
					this.callback(
						[{ contentRect: { width: 400 } } as ResizeObserverEntry],
						this as unknown as ResizeObserver,
					);
				}
				disconnect() {}
			},
		);
		vi.stubGlobal("URL", {
			createObjectURL: () => "blob:test",
			revokeObjectURL: vi.fn(),
		});
		render(<ImagePicker shape={shape} onChange={vi.fn()} />);
		fireEvent.change(screen.getByLabelText(/add image/i), {
			target: {
				files: [new File(["image"], "test.png", { type: "image/png" })],
			},
		});
		expect(
			await screen.findByRole("dialog", { name: "Crop image" }),
		).toBeTruthy();
		expect(screen.getByTestId("cropper").getAttribute("data-shape")).toBe(
			cropShape,
		);
		fireEvent.change(screen.getByRole("slider", { name: "Zoom" }), {
			target: { value: "2" },
		});
		expect(screen.getByTestId("cropper").getAttribute("data-zoom")).toBe("2");
	});
	it("returns the original image when cropping is disabled", () => {
		const onChange = vi.fn();
		const file = new File(["image"], "test.png", { type: "image/png" });
		render(<ImagePicker allowCrop={false} onChange={onChange} />);
		fireEvent.change(screen.getByLabelText(/add image/i), {
			target: { files: [file] },
		});
		expect(onChange).toHaveBeenCalledWith(file);
		expect(screen.queryByRole("dialog")).toBeNull();
	});
});
