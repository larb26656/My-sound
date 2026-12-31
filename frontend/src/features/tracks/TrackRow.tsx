import type { ReactNode } from "react";
import { AlbumArt } from "#/components/AlbumArt";
import type { Track } from "#/lib/api/tracks";
import { TrackRowSkeleton } from "./TrackRow.Skeleton";

export function TrackRow({
	track,
	detail,
	children,
}: {
	track: Track;
	/** Extra context shown after the artist. */
	detail?: string;
	children: ReactNode;
}) {
	return (
		<li className="flex min-h-14 items-center gap-3 rounded-xl transition-colors hover:bg-muted sm:gap-4">
			<AlbumArt
				url={track.display_cover_url}
				className="size-11 rounded-[4px]"
			/>
			<div className="min-w-0 flex-1">
				<p className="truncate text-sm font-semibold">
					{track.title || "Untitled track"}
				</p>
				<p className="mt-1 truncate text-sm text-muted-foreground">
					{track.artist || "Unknown artist"}
					{detail && ` · ${detail}`}
				</p>
			</div>
			{children}
		</li>
	);
}

TrackRow.Skeleton = TrackRowSkeleton;
