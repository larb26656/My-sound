import { afterEach, describe, expect, it, vi } from "vitest";
import { uploadCover } from "./covers";

vi.mock("./client", () => ({
	api: vi.fn(),
	ApiError: class extends Error {},
}));

describe("uploadCover", () => {
	afterEach(() => {
		vi.clearAllMocks();
		vi.unstubAllGlobals();
	});
	it("uploads the image before confirming it", async () => {
		const { api } = await import("./client");
		vi.mocked(api).mockResolvedValueOnce({
			status: 201,
			data: { file_id: "file", upload_url: "/media/put" },
		});
		vi.mocked(api).mockResolvedValueOnce({ status: 200, data: {} });
		const fetchMock = vi.fn().mockResolvedValue({ ok: true });
		vi.stubGlobal("fetch", fetchMock);
		const file = new File(["image"], "cover.webp", { type: "image/webp" });
		await uploadCover("tracks", "track", file);
		expect(fetchMock).toHaveBeenCalledWith("/media/put", {
			method: "PUT",
			body: file,
			credentials: "omit",
		});
		expect(api).toHaveBeenLastCalledWith(
			"/tracks/track/cover/uploads/file/confirm",
			{ method: "POST" },
		);
	});
	it("does not confirm a failed upload", async () => {
		const { api } = await import("./client");
		vi.mocked(api).mockResolvedValueOnce({
			status: 201,
			data: { file_id: "file", upload_url: "/media/put" },
		});
		vi.stubGlobal(
			"fetch",
			vi.fn().mockResolvedValue({ ok: false, status: 413 }),
		);
		await expect(
			uploadCover("playlists", "playlist", new File([], "cover.webp")),
		).rejects.toThrow();
		expect(api).toHaveBeenCalledTimes(1);
	});
});
