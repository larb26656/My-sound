// @vitest-environment jsdom
import {
	cleanup,
	fireEvent,
	render,
	screen,
	waitFor,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ImagePicker } from "./ImagePicker";

vi.mock("react-easy-crop", () => ({
	default: ({
		cropShape,
		cropSize,
	}: {
		cropShape: string;
		cropSize: { width: number };
	}) => (
		<div
			data-testid="cropper"
			data-shape={cropShape}
			data-width={cropSize.width}
		/>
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
	] as const)("should open a %s crop dialog after selecting an image", async (shape, cropShape) => {
		vi.stubGlobal(
			"ResizeObserver",
			class {
				callback: ResizeObserverCallback;
				constructor(callback: ResizeObserverCallback) {
					this.callback = callback;
				}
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
		const input = screen.getByLabelText(/add image/i);
		const file = new File(["image"], "test.png", { type: "image/png" });
		fireEvent.change(input, { target: { files: [file] } });
		expect(
			await screen.findByRole("dialog", { name: "Crop image" }),
		).toBeTruthy();
		expect(
			screen.getByRole("button", { name: "Resize crop area" }),
		).toBeTruthy();
		await waitFor(() =>
			expect(screen.getByTestId("cropper").getAttribute("data-shape")).toBe(
				cropShape,
			),
		);
		expect(screen.queryByRole("slider")).toBeNull();
	});
	it("allows the crop to reach the full image bounds with the keyboard", async () => {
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
		render(<ImagePicker onChange={vi.fn()} />);
		fireEvent.change(screen.getByLabelText(/add image/i), {
			target: {
				files: [new File(["image"], "test.png", { type: "image/png" })],
			},
		});
		const handle = await screen.findByRole("button", {
			name: "Resize crop area",
		});
		await waitFor(() => expect(screen.getByTestId("cropper")).toBeTruthy());
		fireEvent.keyDown(handle, { key: "ArrowRight" });
		fireEvent.keyDown(handle, { key: "ArrowRight" });
		expect(
			Number(screen.getByTestId("cropper").getAttribute("data-width")),
		).toBeCloseTo(400);
	});
});
