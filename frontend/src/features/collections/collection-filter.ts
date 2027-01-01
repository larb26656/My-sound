import type { CollectionTrack } from "#/lib/api/collections";

/** Keep tracks whose title or artist contains the query, ignoring case. */
export function filterCollectionTracks(
	tracks: CollectionTrack[],
	query: string,
) {
	const needle = query.trim().toLocaleLowerCase();
	if (!needle) return tracks;
	return tracks.filter((track) =>
		`${track.title} ${track.artist}`.toLocaleLowerCase().includes(needle),
	);
}
