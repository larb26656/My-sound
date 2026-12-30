import { ArrowDownWideNarrow, ArrowUpNarrowWide } from "lucide-react";
import { type ReactNode, useId } from "react";
import { Button } from "#/components/ui/button";
import {
	Select,
	SelectContent,
	SelectItem,
	SelectTrigger,
	SelectValue,
} from "#/components/ui/select";
import {
	type CollectionSort,
	directionLabel,
	reverseSort,
	type SortCriterion,
	sortBy,
	sortCriteria,
} from "./collection-sort";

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
	const labelId = useId();
	const DirectionIcon =
		sort.by !== "manual" && sort.direction === "desc"
			? ArrowDownWideNarrow
			: ArrowUpNarrowWide;

	return (
		<div className="flex flex-wrap items-center gap-2">
			<span id={labelId} className="text-sm text-muted-foreground">
				Sort by
			</span>
			<Select<SortCriterion>
				items={sortCriteria}
				value={sort.by}
				disabled={disabled}
				onValueChange={(value) => {
					if (value && value !== sort.by) onChange(sortBy(value));
				}}
			>
				<SelectTrigger aria-labelledby={labelId} className="min-w-36">
					<SelectValue />
				</SelectTrigger>
				<SelectContent alignItemWithTrigger={false} align="start">
					{sortCriteria.map(({ value, label }) => (
						<SelectItem key={value} value={value}>
							{label}
						</SelectItem>
					))}
				</SelectContent>
			</Select>
			{sort.by !== "manual" && (
				<Button
					variant="outline"
					disabled={disabled}
					aria-label={`${directionLabel(sort)}, reverse sort direction`}
					onClick={() => onChange(reverseSort(sort))}
				>
					<DirectionIcon data-icon="inline-start" aria-hidden="true" />
					{directionLabel(sort)}
				</Button>
			)}
			{children}
		</div>
	);
}
