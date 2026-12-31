import { Skeleton } from "#/components/ui/skeleton";

export function SoundCardSkeleton() {
	return (
		<div className="w-[clamp(8.5rem,34vw,10rem)] shrink-0">
			<Skeleton className="aspect-square w-full rounded-lg" />
			<Skeleton className="mt-4 h-4 w-3/4" />
			<Skeleton className="mt-2 h-4 w-1/2" />
		</div>
	);
}
