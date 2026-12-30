// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, expect, test, vi } from "vitest";
import { failJson, okJson } from "#/lib/api/test-helpers";
import { collectionKeys, trackKeys } from "#/lib/query-keys";
import {
	useConfirmTrackUpload,
	useEditTrack,
	usePutTrackAudio,
	useTrackAudio,
	useTracks,
} from "./useTracks";

afterEach(() => vi.unstubAllGlobals());
function setup() {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
	});
	const wrapper = ({ children }: { children: ReactNode }) => (
		<QueryClientProvider client={client}>{children}</QueryClientProvider>
	);
	return { client, wrapper };
}

test("loads the next page using the cursor from the API", async () => {
	const fetchMock = vi.fn(async (url: string) =>
		url.includes("cursor=")
			? okJson([{ id: "2" }], { pageSize: 1 })
			: okJson([{ id: "1" }], { pageSize: 1, nextCursor: "a+b" }),
	);
	vi.stubGlobal("fetch", fetchMock);
	const { wrapper } = setup();
	const { result } = renderHook(() => useTracks(1), { wrapper });
	await waitFor(() => expect(result.current.isSuccess).toBe(true));
	const next = await result.current.fetchNextPage();
	expect(fetchMock.mock.calls[1][0]).toBe(
		"/api/v1/tracks?cursor=a%2Bb&pageSize=1",
	);
	expect(next.data?.pages).toHaveLength(2);
	expect(
		next.data?.pages.flatMap((page) => page.tracks).map((track) => track.id),
	).toEqual(["1", "2"]);
	expect(next.hasNextPage).toBe(false);
});

test("editing invalidates list, detail and collections and sends metadata", async () => {
	const fetchMock = vi.fn(async () => okJson({ id: "one" }));
	vi.stubGlobal("fetch", fetchMock);
	const { client, wrapper } = setup();
	client.setQueryData(trackKeys.list(), { pages: [], pageParams: [] });
	client.setQueryData(trackKeys.detail("one"), { id: "one" });
	client.setQueryData(collectionKeys.detail("album"), { tracks: [] });
	const { result } = renderHook(() => useEditTrack(), { wrapper });
	await act(async () => {
		await result.current.mutateAsync({
			id: "one",
			values: { title: "Title", artist: "Artist" },
		});
	});
	expect(fetchMock).toHaveBeenCalledWith(
		"/api/v1/tracks/one/metadata",
		expect.objectContaining({
			method: "PUT",
			body: JSON.stringify({ title: "Title", artist: "Artist" }),
		}),
	);
	expect(client.getQueryState(trackKeys.list())?.isInvalidated).toBe(true);
	expect(
		client.getQueryState(collectionKeys.detail("album"))?.isInvalidated,
	).toBe(true);
	expect(client.getQueryState(trackKeys.detail("one"))?.isInvalidated).toBe(
		true,
	);
});

test("uploads raw file without API authorization and reports upload errors", async () => {
	const fetchMock = vi.fn(async () => ({ ok: false, status: 403 }));
	vi.stubGlobal("fetch", fetchMock);
	const { wrapper } = setup();
	const { result } = renderHook(() => usePutTrackAudio(), { wrapper });
	const file = new File(["audio"], "song.mp3");
	await act(async () => {
		await expect(
			result.current.mutateAsync({
				url: "https://storage.example/upload",
				file,
			}),
		).rejects.toMatchObject({ code: "UPLOAD_FAILED", status: 403 });
	});
	expect(fetchMock).toHaveBeenCalledWith("https://storage.example/upload", {
		method: "PUT",
		body: file,
		credentials: "omit",
	});
});

test("confirmation invalidates cached track and list", async () => {
	vi.stubGlobal(
		"fetch",
		vi.fn(async () => okJson({ id: "one" })),
	);
	const { client, wrapper } = setup();
	client.setQueryData(trackKeys.detail("one"), {});
	client.setQueryData(trackKeys.list(), {});
	const { result } = renderHook(() => useConfirmTrackUpload(), { wrapper });
	await act(async () => {
		await result.current.mutateAsync({ id: "one", fileId: "file" });
	});
	expect(client.getQueryState(trackKeys.detail("one"))?.isInvalidated).toBe(
		true,
	);
	expect(client.getQueryState(trackKeys.list())?.isInvalidated).toBe(true);
});

test("requests a fresh audio URL each time and propagates API failures", async () => {
	const fetchMock = vi
		.fn()
		.mockResolvedValueOnce(okJson({ url: "/media/one" }))
		.mockResolvedValueOnce(failJson(404, { code: "NOT_FOUND" }));
	vi.stubGlobal("fetch", fetchMock);
	const { wrapper } = setup();
	const { result } = renderHook(() => useTrackAudio(), { wrapper });
	await act(async () => {
		expect(await result.current.mutateAsync("one")).toEqual({
			url: "/media/one",
		});
	});
	await act(async () => {
		await expect(result.current.mutateAsync("one")).rejects.toMatchObject({
			code: "NOT_FOUND",
		});
	});
	expect(fetchMock).toHaveBeenCalledTimes(2);
});
