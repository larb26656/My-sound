import { Skeleton } from "#/components/ui/skeleton";
import { TrackRow } from "#/features/tracks/TrackRow";

export function PlaylistDetailSkeleton() {
	return (
		<section className="py-4">
			<div className="mx-auto flex max-w-md flex-col items-center">
				<Skeleton className="aspect-square w-52 rounded-[1.75rem] sm:w-60" />
				<Skeleton className="mt-4 h-7 w-40" />
				<Skeleton className="mt-2 h-4 w-20" />
				<div className="mt-4 flex w-full gap-3">
					<Skeleton className="h-10 flex-1" />
					<Skeleton className="h-10 flex-1" />
				</div>
			</div>
			<ul className="mt-6 space-y-2">
				{["one", "two", "three", "four"].map((i) => (
					<TrackRow.Skeleton key={i} />
				))}
			</ul>
		</section>
	);
}
