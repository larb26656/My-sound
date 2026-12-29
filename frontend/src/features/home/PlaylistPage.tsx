import { useState } from "react";
import { Button } from "#/components/ui/button";
import {
	useAddTracksToPlaylist,
	usePlaylist,
} from "#/hooks/queries/usePlaylists";
import type { Track } from "#/lib/api/tracks";
import { usePlayerStore } from "#/stores/player";
import { AddTracksDialog } from "./AddTracksDialog";
import { PlaylistDetail } from "./PlaylistDetail";

export function PlaylistPage({ playlistId }: { playlistId: string }) {
	const [addOpen, setAddOpen] = useState(false);
	const playlistQuery = usePlaylist(playlistId);
	const addTracks = useAddTracksToPlaylist(playlistId);
	const selectTrack = usePlayerStore((state) => state.selectTrack);
	const playerTrack = usePlayerStore((state) => state.track);
	const playing = usePlayerStore((state) => state.playing);
	const tracks: Track[] = (playlistQuery.data?.tracks ?? []).map(
		({ id, title, artist, duration_seconds }) => ({
			id,
			title,
			artist,
			duration_seconds,
		}),
	);

	const play = () => {
		if (playerTrack && playing) {
			document.querySelector("audio")?.pause();
		} else if (playerTrack) {
			void document.querySelector("audio")?.play();
		} else if (tracks[0]) {
			void selectTrack(tracks[0]);
		}
	};

	const shuffle = () => {
		if (tracks.length) {
			void selectTrack(tracks[Math.floor(Math.random() * tracks.length)]);
		}
	};

	if (playlistQuery.isPending) {
		return (
			<p className="p-6 text-sm text-muted-foreground">Loading playlist...</p>
		);
	}

	if (playlistQuery.isError || !playlistQuery.data) {
		return (
			<p role="alert" className="p-6 text-sm text-destructive">
				Could not load playlist.
			</p>
		);
	}
	const existingTrackIds = (playlistQuery.data.tracks ?? []).flatMap((track) =>
		track.id ? [track.id] : [],
	);
	const submitTracks = (ids: string[]) => {
		void addTracks
			.mutateAsync(ids)
			.then(() => setAddOpen(false))
			.catch(() => undefined);
	};

	return (
		<main className="mx-auto min-h-screen max-w-5xl px-4 py-6 pb-36 sm:px-6 md:px-8">
			<div className="mb-4 flex justify-end">
				<Button onClick={() => setAddOpen(true)}>Add tracks</Button>
			</div>
			<PlaylistDetail
				playlist={playlistQuery.data}
				tracks={tracks}
				onPlay={play}
				onShuffle={shuffle}
				onSelectTrack={(track) => void selectTrack(track)}
			/>
			<AddTracksDialog
				open={addOpen}
				onOpenChange={setAddOpen}
				existingTrackIds={existingTrackIds}
				onAdd={submitTracks}
				isAdding={addTracks.isPending}
				error={
					addTracks.error instanceof Error ? addTracks.error.message : undefined
				}
			/>
		</main>
	);
}
