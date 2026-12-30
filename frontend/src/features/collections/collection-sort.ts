import type {
	CollectionTrack,
	CollectionTrackSort,
	CollectionType,
} from "#/lib/api/collections";
import { formatDate } from "#/lib/date";

type SortField = keyof CollectionTrackSort;
type SortDirection = NonNullable<CollectionTrackSort[SortField]>;

export type SortCriterion = "manual" | SortField;
export type CollectionSort =
	| { by: "manual" }
	| { by: SortField; direction: SortDirection };

export const sortCriteria: { value: SortCriterion; label: string }[] = [
	{ value: "manual", label: "Manual order" },
	{ value: "titleSort", label: "Title" },
	{ value: "addedAtSort", label: "Date added" },
	{ value: "durationSort", label: "Duration" },
];

const fieldInfo: Record<
	SortField,
	{ name: string; initial: SortDirection } & Record<SortDirection, string>
> = {
	titleSort: { name: "title", initial: "asc", asc: "A to Z", desc: "Z to A" },
	addedAtSort: {
		name: "date added",
		initial: "desc",
		asc: "Oldest first",
		desc: "Newest first",
	},
	durationSort: {
		name: "duration",
		initial: "asc",
		asc: "Shortest first",
		desc: "Longest first",
	},
};

export const defaultSort: Record<CollectionType, CollectionSort> = {
	album: { by: "manual" },
	show: { by: "addedAtSort", direction: "desc" },
};

export function sortBy(criterion: SortCriterion): CollectionSort {
	return criterion === "manual"
		? { by: "manual" }
		: { by: criterion, direction: fieldInfo[criterion].initial };
}

export function sortQuery(sort: CollectionSort) {
	if (sort.by === "manual") return undefined;
	const query: CollectionTrackSort = { [sort.by]: sort.direction };
	return query;
}

export function reverseSort(sort: CollectionSort): CollectionSort {
	if (sort.by === "manual") return sort;
	return { ...sort, direction: sort.direction === "asc" ? "desc" : "asc" };
}

export function directionLabel(sort: CollectionSort) {
	return sort.by === "manual" ? "" : fieldInfo[sort.by][sort.direction];
}

export function describeSort(sort: CollectionSort) {
	if (sort.by === "manual") return "Showing manual order.";
	const { name } = fieldInfo[sort.by];
	const label = directionLabel(sort);
	return `Sorted by ${name}, ${sort.by === "titleSort" ? label : label.toLowerCase()}.`;
}

function formatDuration(seconds: number) {
	const hours = Math.floor(seconds / 3600);
	const minutes = Math.floor((seconds % 3600) / 60);
	const rest = String(seconds % 60).padStart(2, "0");
	return hours > 0
		? `${hours}:${String(minutes).padStart(2, "0")}:${rest}`
		: `${minutes}:${rest}`;
}

/** The value a Track is sorted by, when the row does not already show it. */
export function sortedValue(sort: CollectionSort, track: CollectionTrack) {
	if (sort.by === "durationSort") return formatDuration(track.duration_seconds);
	if (sort.by === "addedAtSort") return `Added ${formatDate(track.added_at)}`;
	return undefined;
}
