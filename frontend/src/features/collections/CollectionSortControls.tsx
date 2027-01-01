import type { ReactNode } from "react";
import { SortSelect } from "#/components/SortSelect";
import {
	type CollectionSort,
	directionLabel,
	type SortCriterion,
	sortBy,
	sortCriteria,
} from "./collection-sort";

const directions = {
	titleSort: [
		{ value: "asc", label: "A to Z" },
		{ value: "desc", label: "Z to A" },
	],
	addedAtSort: [
		{ value: "desc", label: "Newest first" },
		{ value: "asc", label: "Oldest first" },
	],
	durationSort: [
		{ value: "asc", label: "Shortest first" },
		{ value: "desc", label: "Longest first" },
	],
} as const;

export function CollectionSortControls({
	sort,
	onChange,
	disabled,
	children,
}: {
	sort: CollectionSort;
	onChange: (sort: CollectionSort) => void;
	disabled?: boolean;
	children?: ReactNode;
}) {
	return (
		<div className="flex flex-wrap items-center justify-end gap-1">
			<SortSelect<SortCriterion>
				label="Sort by"
				value={sort.by}
				options={sortCriteria}
				disabled={disabled}
				onChange={(value) => {
					if (value !== sort.by) onChange(sortBy(value));
				}}
			/>
			{sort.by !== "manual" && (
				<SortSelect<"asc" | "desc">
					label={`${directionLabel(sort)}, sort direction`}
					value={sort.direction}
					options={directions[sort.by]}
					disabled={disabled}
					onChange={(direction) => {
						if (direction !== sort.direction)
							onChange({ by: sort.by, direction });
					}}
				/>
			)}
			{children}
		</div>
	);
}
