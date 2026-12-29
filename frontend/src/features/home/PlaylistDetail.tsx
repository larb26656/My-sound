import { Play, Shuffle } from "lucide-react";
import { Button } from "#/components/ui/button";
import type { components } from "#/lib/api/schema";
import type { Track } from "#/lib/api/tracks";

type Playlist =
	components["schemas"]["internal_modules_playlist_adapter_http.playlistResponse"];

type PlaylistDetailProps = {
	playlist?: Playlist;
	tracks: Track[];
	onPlay: () => void;
	onShuffle: () => void;
	onSelectTrack: (track: Track) => void;
};

const artStyles = ["wave", "glow", "dawn", "road", "cloud", "water", "moon"];

function Artwork({
	art,
	url,
	className = "",
}: {
	art: string;
	url?: string | null;
	className?: string;
}) {
	return (
		<div aria-hidden="true" className={`home-art home-art-${art} ${className}`}>
			{url && (
				<img
					src={url}
					alt=""
					className="absolute inset-0 size-full rounded-[inherit] object-cover"
				/>
			)}
		</div>
	);
}

export function PlaylistDetail({
	playlist,
	tracks,
	onPlay,
	onShuffle,
	onSelectTrack,
}: PlaylistDetailProps) {
	return (
		<section
			aria-labelledby="playlist-preview-heading"
			className="rounded-3xl bg-muted/50 p-4 sm:p-6"
		>
			<div className="mx-auto flex max-w-md flex-col items-center text-center">
				<Artwork
					art="road"
					url={playlist?.cover_url}
					className="aspect-square w-52 rounded-[1.75rem] shadow-xl sm:w-60"
				/>
				<h2 id="playlist-preview-heading" className="mt-4 text-2xl font-bold">
					{playlist?.name || "Playlist"}
				</h2>
				<p className="text-muted-foreground">
					{tracks.length} {tracks.length === 1 ? "sound" : "sounds"}
				</p>
				<div className="mt-4 flex w-full gap-3">
					<Button size="lg" className="flex-1" onClick={onPlay}>
						<Play fill="currentColor" />
						Play
					</Button>
					<Button variant="secondary" className="flex-1" onClick={onShuffle}>
						<Shuffle className="size-5" />
						Shuffle
					</Button>
				</div>
				<ul className="mt-4 w-full divide-y divide-border/70 text-left">
					{tracks.map((track, index) => (
						<li
							key={track.id ?? index}
							className="flex min-h-14 items-center gap-3 py-1"
						>
							<Artwork
								art={artStyles[index % artStyles.length]}
								url={track.cover_url}
								className="size-11 shrink-0 rounded-xl"
							/>
							<div className="min-w-0 flex-1">
								<p className="truncate font-semibold">
									{track.title || "Untitled track"}
								</p>
								<p className="text-sm text-muted-foreground">
									{track.artist || "Unknown artist"}
								</p>
							</div>
							<Button
								variant="ghost"
								size="icon-sm"
								aria-label={`Play ${track.title || "track"}`}
								onClick={() => onSelectTrack(track)}
							>
								<Play className="size-4" />
							</Button>
						</li>
					))}
				</ul>
			</div>
		</section>
	);
}
