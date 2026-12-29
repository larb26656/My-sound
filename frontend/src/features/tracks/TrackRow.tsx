import type { ReactNode } from "react";
import { AlbumArt } from "#/components/AlbumArt";
import type { Track } from "#/lib/api/tracks";

export function TrackRow({
	track,
	children,
}: {
	track: Track;
	children: ReactNode;
}) {
	return (
		<li className="flex min-h-[4.5rem] items-center gap-3 rounded-xl px-3 transition-colors hover:bg-muted sm:gap-4 sm:px-4">
			<AlbumArt url={track.cover_url} className="size-11 rounded-xl" />
			<div className="min-w-0 flex-1">
				<p className="truncate text-sm font-semibold">
					{track.title || "Untitled track"}
				</p>
				<p className="mt-1 truncate text-sm text-muted-foreground">
					{track.artist || "Unknown artist"}
				</p>
			</div>
			{children}
		</li>
	);
}
