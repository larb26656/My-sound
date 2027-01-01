import { Skeleton } from "#/components/ui/skeleton";
import { cn } from "#/lib/utils";

export function TrackRowSkeleton({ className }: { className?: string }) {
	return (
		<li
			className={cn(
				"flex min-h-14 items-center gap-3 p-1.5 sm:gap-4",
				className,
			)}
		>
			<Skeleton className="size-11 shrink-0 rounded-[4px]" />
			<div className="flex-1">
				<Skeleton className="h-4 w-36 max-w-full" />
				<Skeleton className="mt-2 h-3 w-24" />
			</div>
			<Skeleton className="size-9 shrink-0" />
			<Skeleton className="size-9 shrink-0" />
		</li>
	);
}
