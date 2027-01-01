import type { ReactNode } from "react";
import { MediaCardSkeleton } from "./MediaCard.Skeleton";
export const mediaCardClassName =
	"block w-[clamp(8.5rem,34vw,10rem)] shrink-0 text-left";
export const mediaCardListClassName =
	"-mx-4 flex gap-4 overflow-x-auto px-4 pb-2 sm:-mx-6 sm:px-6 md:mx-0 md:px-0";
export const mediaCardArtClassName =
	"aspect-square w-full rounded-lg shadow-md";
export function MediaCard({
	art,
	title,
	subtitle,
}: {
	art: ReactNode;
	title: string;
	subtitle: string;
}) {
	return (
		<>
			{art}
			<h3 className="mt-4 truncate font-semibold">{title}</h3>
			<p className="truncate text-sm text-muted-foreground">{subtitle}</p>
		</>
	);
}
MediaCard.Skeleton = MediaCardSkeleton;
