import { Disc3, type LucideIcon, Podcast } from "lucide-react";
import type { CollectionType } from "#/lib/api/collections";

type CollectionTypeInfo = {
	label: string;
	noun: string;
	summary: string;
	missingName: string;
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
		Icon: Disc3,
	},
	show: {
		label: "Show",
		noun: "show",
		summary: "Episodes of an ongoing program",
		missingName: "Please enter a show name",
		Icon: Podcast,
	},
};
