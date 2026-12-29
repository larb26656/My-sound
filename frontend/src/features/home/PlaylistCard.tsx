import { Link } from "@tanstack/react-router";
import { AlbumArt } from "#/components/AlbumArt";
import type { components } from "#/lib/api/schema";

type Playlist =
	components["schemas"]["internal_modules_playlist_adapter_http.playlistResponse"];

export function PlaylistCard({ playlist }: { playlist: Playlist }) {
	const content = (
		<>
			<AlbumArt url={playlist.cover_url} className="size-11 rounded-xl" />
			<div className="min-w-0 flex-1">
				<h3 className="truncate text-sm font-semibold">
					{playlist.name || "Untitled playlist"}
				</h3>
				<p className="mt-1 text-sm text-muted-foreground">Playlist</p>
			</div>
		</>
	);
	const rowClass =
		"flex min-h-[4.5rem] items-center gap-3 rounded-xl px-3 sm:gap-4 sm:px-4";

	return (
		<li className="min-w-0">
			{playlist.id ? (
				<Link
					to="/playlist/$playlistId"
					params={{ playlistId: playlist.id }}
					className={`${rowClass} transition-colors hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring`}
				>
					{content}
				</Link>
			) : (
				<div className={rowClass}>{content}</div>
			)}
		</li>
	);
}
