import { Skeleton } from "#/components/ui/skeleton";
import { TrackRow } from "#/features/tracks/TrackRow";

export function CollectionDetailSkeleton() {
	return (
		<div className="mx-auto max-w-md space-y-8">
			<div className="flex flex-col items-center">
				<Skeleton className="aspect-square w-52 rounded-[1.75rem] sm:w-60" />
				<Skeleton className="mt-5 h-5 w-16" />
				<Skeleton className="mt-2 h-7 w-40" />
				<Skeleton className="mt-4 h-9 w-32" />
			</div>
			<div>
				<Skeleton className="h-5 w-36" />
				<Skeleton className="mt-2 h-4 w-full" />
				<Skeleton className="mt-2 h-4 w-3/4" />
			</div>
			<div>
				<Skeleton className="h-5 w-24" />
				<ul className="mt-4 space-y-2">
					{["one", "two", "three", "four"].map((i) => (
						<TrackRow.Skeleton key={i} />
					))}
				</ul>
			</div>
		</div>
	);
}
