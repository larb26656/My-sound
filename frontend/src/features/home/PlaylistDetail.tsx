import { Play, Shuffle } from "lucide-react";
import { AlbumArt } from "#/components/AlbumArt";
import { Button } from "#/components/ui/button";
import { TrackRow } from "#/features/tracks/TrackRow";
import type { components } from "#/lib/api/schema";
import type { Track } from "#/lib/api/tracks";
import { PlaylistDetailSkeleton } from "./PlaylistDetail.Skeleton";

type Playlist =
	components["schemas"]["internal_modules_playlist_adapter_http.playlistResponse"];

type PlaylistDetailProps = {
	playlist?: Playlist;
	tracks: Track[];
	trackCount?: number;
	onPlay: () => void;
	onShuffle: () => void;
	onSelectTrack: (track: Track) => void;
};

export function PlaylistDetail({
	playlist,
	tracks,
	trackCount = tracks.length,
	onPlay,
	onShuffle,
	onSelectTrack,
}: PlaylistDetailProps) {
	return (
		<section aria-labelledby="playlist-preview-heading" className="py-4">
			<div className="mx-auto flex max-w-md flex-col items-center text-center">
				<AlbumArt
					url={playlist?.cover_url}
					className="aspect-square w-52 rounded-[1.75rem] shadow-xl sm:w-60"
				/>
				<h2 id="playlist-preview-heading" className="mt-4 text-2xl font-bold">
					{playlist?.name || "Playlist"}
				</h2>
				{playlist?.description && (
					<p className="mt-2 whitespace-pre-wrap text-sm text-muted-foreground">
						{playlist.description}
					</p>
				)}
				<p className="text-muted-foreground">
					{trackCount} {trackCount === 1 ? "sound" : "sounds"}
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
			</div>
			<ul className="mt-6 space-y-2 sm:space-y-1">
				{tracks.map((track, index) => (
					<TrackRow
						key={track.id ?? index}
						track={track}
						detail={
							track.collection
								? `${track.collection.type === "show" ? "Show" : "Album"} · ${track.collection.name}`
								: undefined
						}
					>
						<Button
							variant="ghost"
							size="icon"
							aria-label={`Play ${track.title || "track"}`}
							onClick={() => onSelectTrack(track)}
						>
							<Play className="size-4" />
						</Button>
					</TrackRow>
				))}
			</ul>
		</section>
	);
}

PlaylistDetail.Skeleton = PlaylistDetailSkeleton;
