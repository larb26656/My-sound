import { Link } from "@tanstack/react-router";
import { Play } from "lucide-react";
import type { components } from "#/lib/api/schema";

type Playlist =
	components["schemas"]["internal_modules_playlist_adapter_http.playlistResponse"];

type PlaylistCardProps = {
	playlist: Playlist;
	art: string;
};

function Artwork({ art, url }: { art: string; url?: string | null }) {
	return (
		<div
			aria-hidden="true"
			className={`home-art home-art-${art} size-20 shrink-0 rounded-2xl`}
		>
			{url && (
				<img
					src={url}
					alt=""
					className="absolute inset-0 size-full rounded-2xl object-cover"
				/>
			)}
		</div>
	);
}

export function PlaylistCard({ playlist, art }: PlaylistCardProps) {
	return (
		<li className="flex min-h-24 items-center gap-4 rounded-2xl px-1">
			<Artwork art={art} url={playlist.cover_url} />
			<div className="min-w-0 flex-1">
				<h3 className="truncate text-lg font-bold">
					{playlist.name || "Untitled playlist"}
				</h3>
				<p className="text-muted-foreground">Playlist</p>
			</div>
			{playlist.id && (
				<Link
					to="/playlist/$playlistId"
					params={{ playlistId: playlist.id }}
					aria-label={`Show ${playlist.name || "playlist"}`}
					className="inline-flex size-9 items-center justify-center rounded-md hover:bg-muted"
				>
					<Play />
				</Link>
			)}
		</li>
	);
}
