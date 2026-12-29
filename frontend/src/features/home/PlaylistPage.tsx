import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { ImagePicker } from "#/components/ImagePicker";
import { Button } from "#/components/ui/button";
import {
	useAddTracksToPlaylist,
	usePlaylist,
} from "#/hooks/queries/usePlaylists";
import { removeCover, uploadCover } from "#/lib/api/covers";
import type { Track } from "#/lib/api/tracks";
import { playlistKeys } from "#/lib/query-keys";
import { usePlayerStore } from "#/stores/player";
import { AddTracksDialog } from "./AddTracksDialog";
import { PlaylistDetail } from "./PlaylistDetail";

export function PlaylistPage({ playlistId }: { playlistId: string }) {
	const [addOpen, setAddOpen] = useState(false);
	const [coverOpen, setCoverOpen] = useState(false);
	const [coverBusy, setCoverBusy] = useState(false);
	const [coverError, setCoverError] = useState<string>();
	const client = useQueryClient();
	const playlistQuery = usePlaylist(playlistId);
	const addTracks = useAddTracksToPlaylist(playlistId);
	const selectTrack = usePlayerStore((state) => state.selectTrack);
	const playerTrack = usePlayerStore((state) => state.track);
	const playing = usePlayerStore((state) => state.playing);
	const tracks: Track[] = (playlistQuery.data?.tracks ?? []).map(
		({ id, title, artist, duration_seconds, cover_url }) => ({
			id,
			title,
			artist,
			duration_seconds,
			cover_url,
		}),
	);
	async function updateCover(file?: File) {
		setCoverBusy(true);
		setCoverError(undefined);
		try {
			if (file) await uploadCover("playlists", playlistId, file);
			else await removeCover("playlists", playlistId);
			await client.invalidateQueries({ queryKey: playlistKeys.all });
			setCoverOpen(false);
		} catch (caught) {
			setCoverError(
				caught instanceof Error ? caught.message : "Could not update cover",
			);
		} finally {
			setCoverBusy(false);
		}
	}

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
			<div className="mb-4 flex justify-end gap-2">
				<Button variant="outline" onClick={() => setCoverOpen(!coverOpen)}>
					Edit cover
				</Button>
				<Button onClick={() => setAddOpen(true)}>Add tracks</Button>
			</div>
			{coverOpen && (
				<div className="mb-4 space-y-3 rounded-xl border p-4">
					<ImagePicker
						label="Cover image"
						imageURL={playlistQuery.data.cover_url}
						disabled={coverBusy}
						onChange={(file) => void updateCover(file)}
					/>
					{playlistQuery.data.cover_url && (
						<Button
							variant="outline"
							disabled={coverBusy}
							onClick={() => {
								if (window.confirm("Remove this cover?")) void updateCover();
							}}
						>
							Remove cover
						</Button>
					)}
					{coverBusy && <p>Uploading cover...</p>}
					{coverError && (
						<p role="alert" className="text-destructive">
							{coverError}
						</p>
					)}
				</div>
			)}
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
