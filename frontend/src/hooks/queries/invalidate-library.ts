import type { QueryClient, QueryKey } from "@tanstack/react-query";
import { collectionKeys, playlistKeys, trackKeys } from "#/lib/query-keys";

/**
 * Refresh every view that shows Tracks, their Collection membership, or the
 * covers derived from it. Pass narrower keys to leave some views untouched.
 */
export async function invalidateLibrary(
	client: QueryClient,
	{
		collections = collectionKeys.all,
		tracks = [trackKeys.all],
	}: { collections?: QueryKey; tracks?: QueryKey[] } = {},
) {
	await Promise.all(
		[collections, ...tracks, playlistKeys.all].map((queryKey) =>
			client.invalidateQueries({ queryKey }),
		),
	);
}
