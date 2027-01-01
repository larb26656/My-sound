// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, expect, test, vi } from "vitest";
import type { Collection, CollectionTrack } from "#/lib/api/collections";
import { okJson } from "#/lib/api/test-helpers";
import { collectionKeys, playlistKeys, trackKeys } from "#/lib/query-keys";
import {
	useAddTracksToCollection,
	useDeleteCollection,
	useEditCollection,
	useRemoveTrackFromCollection,
} from "./useCollections";

afterEach(() => vi.unstubAllGlobals());

function setup() {
	const client = new QueryClient();
	const wrapper = ({ children }: { children: ReactNode }) => (
		<QueryClientProvider client={client}>{children}</QueryClientProvider>
	);
	return { client, wrapper };
}

const noContent = { ok: true, status: 204 };

/** Answer only the one expected request, given as "METHOD /path". */
function stubRequest(expected: string, response: unknown) {
	const fetcher = vi.fn(async (url: string, init?: RequestInit) => {
		const request = `${init?.method ?? "GET"} ${url}`;
		if (request !== expected) throw new Error(`Unexpected request: ${request}`);
		return response;
	});
	vi.stubGlobal("fetch", fetcher);
	return fetcher;
}

const manual = collectionKeys.detailPage("one");
const sorted = collectionKeys.sortedDetail("one", { titleSort: "asc" });

function detailPage(
	detail: Collection & { tracks: CollectionTrack[]; track_ids: string[] },
) {
	return {
		pages: [{ detail, nextCursor: undefined }],
		pageParams: [undefined],
	};
}
const before: Collection = {
	id: "one",
	name: "Before",
	description: null,
	type: "album",
	cover_url: null,
	created_at: "2026-01-01T00:00:00Z",
	updated_at: "2026-01-01T00:00:00Z",
};

function member(id: string, position: number): CollectionTrack {
	return {
		id,
		title: id,
		artist: "Artist",
		cover_url: null,
		display_cover_url: null,
		duration_seconds: 120,
		state: "ready",
		position,
		added_at: "2026-01-03T00:00:00Z",
	};
}

test("editing updates every cached view and keeps each view's tracks", async () => {
	const changes = { name: "After", type: "show" } as const;
	const saved: Collection = { ...before, ...changes };
	const fetcher = stubRequest("PATCH /api/v1/collections/one", okJson(saved));
	const [b, a] = [member("b", 0), member("a", 1)];
	const { client, wrapper } = setup();
	client.setQueryData(
		manual,
		detailPage({ ...before, tracks: [b, a], track_ids: ["b", "a"] }),
	);
	client.setQueryData(
		sorted,
		detailPage({ ...before, tracks: [a, b], track_ids: ["b", "a"] }),
	);
	client.setQueryData(trackKeys.list(), {});
	const { result } = renderHook(() => useEditCollection("one"), { wrapper });

	await act(async () => {
		await result.current.mutateAsync(changes);
	});

	expect(fetcher.mock.calls[0][1]?.body).toBe(JSON.stringify(changes));
	expect(client.getQueryData(manual)).toEqual(
		detailPage({ ...saved, tracks: [b, a], track_ids: ["b", "a"] }),
	);
	expect(client.getQueryData(sorted)).toEqual(
		detailPage({ ...saved, tracks: [a, b], track_ids: ["b", "a"] }),
	);
	for (const key of [manual, sorted, trackKeys.list()]) {
		expect(client.getQueryState(key)?.isInvalidated).toBe(true);
	}
});

test("deleting drops every cached view of the collection", async () => {
	stubRequest("DELETE /api/v1/collections/one", noContent);
	const { client, wrapper } = setup();
	client.setQueryData(
		manual,
		detailPage({ ...before, tracks: [], track_ids: [] }),
	);
	client.setQueryData(
		sorted,
		detailPage({ ...before, tracks: [], track_ids: [] }),
	);
	client.setQueryData(collectionKeys.list(), {
		pages: [{ collections: [before], nextCursor: undefined }],
		pageParams: [undefined],
	});
	const { result } = renderHook(
		() => useDeleteCollection("one", async () => undefined),
		{ wrapper },
	);

	await act(async () => {
		await result.current.mutateAsync();
	});

	expect(client.getQueryData(manual)).toBeUndefined();
	expect(client.getQueryData(sorted)).toBeUndefined();
	expect(client.getQueryData(collectionKeys.list())).toEqual({
		pages: [{ collections: [], nextCursor: undefined }],
		pageParams: [undefined],
	});
});

test.each([
	{
		change: "adding a track",
		request: "POST /api/v1/collections/one/tracks",
		response: okJson(member("t", 0), undefined, 201),
		body: JSON.stringify({ track_id: "t" }),
		useChange: () => {
			const add = useAddTracksToCollection("one");
			return () =>
				add.mutateAsync({
					inputs: [{ track_id: "t" }],
					onAdded: () => undefined,
				});
		},
	},
	{
		change: "removing a track",
		request: "DELETE /api/v1/collections/one/tracks/t",
		response: noContent,
		body: undefined,
		useChange: () => {
			const remove = useRemoveTrackFromCollection("one");
			return () => remove.mutateAsync("t");
		},
	},
	{
		change: "deleting the collection",
		request: "DELETE /api/v1/collections/one",
		response: noContent,
		body: undefined,
		useChange: () => {
			const remove = useDeleteCollection("one", async () => undefined);
			return () => remove.mutateAsync();
		},
	},
])("$change refreshes covers shown in playlists", async ({
	request,
	response,
	body,
	useChange,
}) => {
	const fetcher = stubRequest(request, response);
	const { client, wrapper } = setup();
	const playlist = playlistKeys.detail("mix");
	client.setQueryData(playlist, {});
	const { result } = renderHook(useChange, { wrapper });

	await act(async () => {
		await result.current();
	});

	expect(fetcher).toHaveBeenCalledTimes(1);
	expect(fetcher.mock.calls[0][1]?.body).toBe(body);
	expect(client.getQueryState(playlist)?.isInvalidated).toBe(true);
});
