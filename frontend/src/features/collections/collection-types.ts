import { Disc3, type LucideIcon, Podcast } from "lucide-react";
import type { CollectionType } from "#/lib/api/collections";

type CollectionTypeInfo = {
	label: string;
	noun: string;
	summary: string;
	missingName: string;
	/** What the Collection's Tracks are called, in singular and plural. */
	item: string;
	items: string;
	itemsHeading: string;
	Icon: LucideIcon;
};

export const collectionTypes = [
	"album",
	"show",
] as const satisfies readonly CollectionType[];

/** Wording and icon that distinguish each Collection type. */
export const collectionTypeInfo: Record<CollectionType, CollectionTypeInfo> = {
	album: {
		label: "Album",
		noun: "album",
		summary: "A set of music tracks",
		missingName: "Please enter an album name",
		item: "track",
		items: "tracks",
		itemsHeading: "Tracks",
		Icon: Disc3,
	},
	show: {
		label: "Show",
		noun: "show",
		summary: "Episodes of an ongoing program",
		missingName: "Please enter a show name",
		item: "episode",
		items: "episodes",
		itemsHeading: "Episodes",
		Icon: Podcast,
	},
};

/** Format a count such as "1 episode" or "3 tracks". */
export function countItems(type: CollectionType, count: number) {
	const { item, items } = collectionTypeInfo[type];
	return `${count} ${count === 1 ? item : items}`;
}
