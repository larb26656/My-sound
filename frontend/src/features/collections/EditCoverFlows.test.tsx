// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { EditTrackDialog } from "#/features/tracks/EditTrackDialog";
import { EditCollectionDialog } from "./EditCollectionDialog";

const mocks = vi.hoisted(() => ({
	editTrack: vi.fn(),
	editCollection: vi.fn(),
	upload: vi.fn(),
	toast: vi.fn(),
}));
vi.mock("#/components/ui/toaster", () => ({
	toastManager: { add: mocks.toast },
}));
vi.mock("#/hooks/queries", () => ({
	useEditTrack: () => ({ mutateAsync: mocks.editTrack }),
	useEditCollection: () => ({ mutateAsync: mocks.editCollection }),
	invalidateLibrary: vi.fn(),
}));
vi.mock("#/lib/api/covers", () => ({
	uploadCover: mocks.upload,
	removeCover: vi.fn(),
}));
vi.mock("#/components/CoverPicker", () => ({
	CoverPicker: ({ onChange }: { onChange: (file: File) => void }) => (
		<button
			type="button"
			onClick={() => onChange(new File(["cover"], "cover.webp"))}
		>
			Choose cover
		</button>
	),
}));
afterEach(() => {
	cleanup();
	vi.resetAllMocks();
});
for (const kind of ["track", "collection"] as const) {
	test(`${kind} retries the cover without resaving details`, async () => {
		mocks.editTrack.mockResolvedValue({});
		mocks.editCollection.mockResolvedValue({
			id: "c1",
			type: "album",
			name: "Updated",
		});
		mocks.upload
			.mockRejectedValueOnce(new Error("offline"))
			.mockResolvedValueOnce(undefined);
		const done = vi.fn();
		const content =
			kind === "track" ? (
				<EditTrackDialog
					track={{ id: "t1", title: "Original", artist: "Artist" }}
					onOpenChange={done}
				/>
			) : (
				<EditCollectionDialog
					collection={{
						id: "c1",
						type: "album",
						name: "Original",
						cover_url: null,
						description: null,
						created_at: "2026-01-01",
						updated_at: "2026-01-01",
					}}
					onClose={vi.fn()}
					onSaved={done}
				/>
			);
		render(
			<QueryClientProvider client={new QueryClient()}>
				{content}
			</QueryClientProvider>,
		);
		const user = userEvent.setup();
		const field = screen.getByLabelText(
			kind === "track" ? "Title" : "Album name",
		);
		await user.clear(field);
		await user.type(field, "Updated");
		await user.click(screen.getByRole("button", { name: "Choose cover" }));
		await user.click(screen.getByRole("button", { name: "Save changes" }));
		if (kind === "track") {
			expect((await screen.findByRole("alert")).textContent).toContain(
				"details were saved",
			);
		} else {
			await waitFor(() =>
				expect(mocks.toast).toHaveBeenCalledWith(
					expect.objectContaining({
						description: expect.stringContaining("details were saved"),
					}),
				),
			);
		}
		await user.click(screen.getByRole("button", { name: "Save changes" }));
		await waitFor(() => expect(done).toHaveBeenCalled());
		expect(
			kind === "track" ? mocks.editTrack : mocks.editCollection,
		).toHaveBeenCalledTimes(1);
		expect(mocks.upload).toHaveBeenCalledTimes(2);
	});
}
