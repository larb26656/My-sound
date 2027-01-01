// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { CreateRadioStationDialog } from "./CreateRadioStationDialog";

const mocks = vi.hoisted(() => ({ create: vi.fn(), upload: vi.fn() }));
vi.mock("#/components/CoverPicker", () => ({
	CoverPicker: ({ onChange }: { onChange: (file: File) => void }) => (
		<button
			type="button"
			onClick={() =>
				onChange(new File(["cover"], "cover.webp", { type: "image/webp" }))
			}
		>
			Choose cover
		</button>
	),
}));
vi.mock("#/lib/api/covers", () => ({ uploadCover: mocks.upload }));
vi.mock("#/lib/api/radio", () => ({ createRadioStation: mocks.create }));
afterEach(() => {
	cleanup();
	vi.resetAllMocks();
});

test("retries a failed cover upload without creating the station again", async () => {
	const station = {
		id: "station-1",
		name: "Jazz",
		stream_url: "https://example.com/live",
		created_at: "2026-01-01T00:00:00Z",
	};
	mocks.create.mockResolvedValue(station);
	mocks.upload
		.mockRejectedValueOnce(new Error("offline"))
		.mockResolvedValueOnce(undefined);
	const onOpenChange = vi.fn();
	const client = new QueryClient({
		defaultOptions: { mutations: { retry: false }, queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<CreateRadioStationDialog open onOpenChange={onOpenChange} />
		</QueryClientProvider>,
	);
	const user = userEvent.setup();
	await user.type(screen.getByLabelText("Name"), "Jazz");
	await user.type(screen.getByLabelText("Stream URL"), station.stream_url);
	await user.click(screen.getByRole("button", { name: "Choose cover" }));
	await user.click(screen.getByRole("button", { name: "Add station" }));
	expect((await screen.findByRole("alert")).textContent).toContain(
		"Station created, but its cover could not be uploaded",
	);
	expect(mocks.create).toHaveBeenCalledTimes(1);
	expect(mocks.upload).toHaveBeenCalledWith(
		"radio-stations",
		"station-1",
		expect.any(File),
	);
	await user.click(screen.getByRole("button", { name: "Add station" }));
	await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
	expect(mocks.create).toHaveBeenCalledTimes(1);
	expect(mocks.upload).toHaveBeenCalledTimes(2);
});

test("retries an edited station cover without saving station details again", async () => {
	const station = {
		id: "station-1",
		name: "Jazz",
		stream_url: "https://example.com/live",
		created_at: "2026-01-01T00:00:00Z",
	};
	const mutate = vi.fn((_values, options) =>
		options.onSuccess({ ...station, name: "Jazz FM" }),
	);
	mocks.upload
		.mockRejectedValueOnce(new Error("offline"))
		.mockResolvedValueOnce(undefined);
	const close = vi.fn();
	const { RadioStationFormDialog } = await import("./RadioStationFormDialog");
	render(
		<QueryClientProvider client={new QueryClient()}>
			<RadioStationFormDialog
				open
				station={station}
				title="Edit radio station"
				submitLabel="Save changes"
				pendingLabel="Saving..."
				initialValues={{ name: station.name, stream_url: station.stream_url }}
				mutation={{ isPending: false, error: null, mutate, reset: vi.fn() }}
				onClose={close}
			/>
		</QueryClientProvider>,
	);
	const user = userEvent.setup();
	await user.clear(screen.getByLabelText("Name"));
	await user.type(screen.getByLabelText("Name"), "Jazz FM");
	await user.click(screen.getByRole("button", { name: "Choose cover" }));
	await user.click(screen.getByRole("button", { name: "Save changes" }));
	expect((await screen.findByRole("alert")).textContent).toContain(
		"Station details were saved",
	);
	await user.click(screen.getByRole("button", { name: "Save changes" }));
	await waitFor(() => expect(close).toHaveBeenCalled());
	expect(mutate).toHaveBeenCalledTimes(1);
	expect(mocks.upload).toHaveBeenCalledTimes(2);
});
