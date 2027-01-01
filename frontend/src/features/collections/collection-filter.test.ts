import { expect, test } from "vitest";
import type { CollectionTrack } from "#/lib/api/collections";
import { filterCollectionTracks } from "./collection-filter";

const tracks: CollectionTrack[] = [
	{
		id: "track-1",
		title: "Midnight City",
		artist: "The Night Owls",
		state: "ready",
		cover_url: null,
		display_cover_url: null,
		added_at: "2026-01-01T00:00:00Z",
		duration_seconds: 220,
		position: 0,
	},
	{
		id: "track-2",
		title: "After Hours",
		artist: "Aster",
		state: "ready",
		cover_url: null,
		display_cover_url: null,
		added_at: "2026-01-02T00:00:00Z",
		duration_seconds: 180,
		position: 1,
	},
];

test("keeps tracks whose title or artist matches the query", () => {
	expect(filterCollectionTracks(tracks, "  night ")).toEqual([tracks[0]]);
	expect(filterCollectionTracks(tracks, "aster")).toEqual([tracks[1]]);
});

test("returns every track when the query is blank", () => {
	expect(filterCollectionTracks(tracks, "   ")).toEqual(tracks);
});
