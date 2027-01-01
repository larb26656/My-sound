// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { EditPlaylistDialog } from "./EditPlaylistDialog";

const mocks = vi.hoisted(() => ({
	edit: vi.fn(),
	upload: vi.fn(),
	remove: vi.fn(),
}));
vi.mock("#/hooks/queries/usePlaylists", () => ({
	useEditPlaylist: () => ({ mutateAsync: mocks.edit }),
}));
vi.mock("#/lib/api/covers", () => ({
	uploadCover: mocks.upload,
	removeCover: mocks.remove,
}));
vi.mock("#/components/CoverPicker", () => ({
	CoverPicker: ({ onChange }: { onChange: (file: File) => void }) => (
		<button
			type="button"
			onClick={() => onChange(new File(["image"], "cover.webp"))}
		>
			Choose cover
		</button>
	),
}));
afterEach(() => {
	cleanup();
	vi.resetAllMocks();
});
test("retries the cover without saving playlist details again", async () => {
	mocks.edit.mockResolvedValue({});
	mocks.upload
		.mockRejectedValueOnce(new Error("Upload failed"))
		.mockResolvedValueOnce(undefined);
	const close = vi.fn();
	render(
		<QueryClientProvider client={new QueryClient()}>
			<EditPlaylistDialog
				playlist={{ id: "p1", name: "Original" }}
				playlistId="p1"
				open
				onOpenChange={close}
			/>
		</QueryClientProvider>,
	);
	const user = userEvent.setup();
	await user.clear(screen.getByLabelText("Name"));
	await user.type(screen.getByLabelText("Name"), "Updated");
	await user.click(screen.getByRole("button", { name: "Choose cover" }));
	await user.click(screen.getByRole("button", { name: "Save changes" }));
	expect((await screen.findByRole("alert")).textContent).toContain(
		"Playlist details were saved",
	);
	expect(close).not.toHaveBeenCalled();
	await user.click(screen.getByRole("button", { name: "Save changes" }));
	expect(mocks.edit).toHaveBeenCalledTimes(1);
	expect(mocks.upload).toHaveBeenCalledTimes(2);
	expect(close).toHaveBeenCalledWith(false);
});
