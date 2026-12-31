import { useState } from "react";
import { EditCoverDialog } from "#/components/EditCoverDialog";
import { ErrorState } from "#/components/ErrorState";
import { AppBar, AppBarBackButton } from "#/components/layout/AppBar";
import { PageContainer } from "#/components/layout/PageContainer";
import { Button } from "#/components/ui/button";
import {
	useAddTracksToPlaylist,
	useEditPlaylist,
	usePlaylist,
} from "#/hooks/queries/usePlaylists";
import type { Track } from "#/lib/api/tracks";
import { usePlayerStore } from "#/stores/player";
import { AddTracksDialog } from "./AddTracksDialog";
import { EditPlaylistDialog } from "./EditPlaylistDialog";
import { PlaylistActions } from "./PlaylistActions";
import { PlaylistDetail } from "./PlaylistDetail";

export function PlaylistPage({ playlistId }: { playlistId: string }) {
	const [addOpen, setAddOpen] = useState(false);
	const [editOpen, setEditOpen] = useState(false);
	const [coverOpen, setCoverOpen] = useState(false);
	const playlistQuery = usePlaylist(playlistId);
	const addTracks = useAddTracksToPlaylist(playlistId);
	const editPlaylist = useEditPlaylist(playlistId);
	const selectTrack = usePlayerStore((state) => state.selectTrack);
	const playerTrack = usePlayerStore((state) => state.track);
	const playing = usePlayerStore((state) => state.playing);
	const tracks: Track[] = (playlistQuery.data?.tracks ?? []).map((track) => ({
		id: track.id,
		title: track.title,
		artist: track.artist,
		duration_seconds: track.duration_seconds,
		cover_url: track.cover_url,
		display_cover_url: track.display_cover_url,
		state:
			track.state === "draft" || track.state === "ready"
				? track.state
				: undefined,
		collection:
			track.collection?.id &&
			track.collection.name &&
			(track.collection.type === "album" || track.collection.type === "show")
				? {
						id: track.collection.id,
						name: track.collection.name,
						type: track.collection.type,
					}
				: null,
	}));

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
			<>
				<AppBar
					title="Playlist"
					persistent
					left={<AppBarBackButton to="/playlists" />}
				/>
				<PageContainer className="py-6">
					<div>
						<output className="sr-only">Loading playlist...</output>
						<div aria-hidden="true">
							<PlaylistDetail.Skeleton />
						</div>
					</div>
				</PageContainer>
			</>
		);
	}

	if (!playlistQuery.data) {
		return (
			<>
				<AppBar
					title="Playlist"
					persistent
					left={<AppBarBackButton to="/playlists" />}
				/>
				<PageContainer>
					<ErrorState
						error={playlistQuery.error ?? "Could not load playlist."}
						title="Could not load playlist"
						message="Please try again."
						action={
							<Button
								variant="outline"
								onClick={() => void playlistQuery.refetch()}
							>
								Try again
							</Button>
						}
					/>
				</PageContainer>
			</>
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
		<>
			<AppBar
				title="Playlist"
				persistent
				left={<AppBarBackButton to="/playlists" />}
				right={
					<PlaylistActions
						onEdit={() => {
							editPlaylist.reset();
							setEditOpen(true);
						}}
						onEditCover={() => setCoverOpen(true)}
						onAddTracks={() => setAddOpen(true)}
					/>
				}
			/>
			<PageContainer className="py-6">
				<EditCoverDialog
					open={coverOpen}
					onOpenChange={setCoverOpen}
					entity="playlists"
					id={playlistId}
					url={playlistQuery.data.cover_url}
				/>
				<PlaylistDetail
					playlist={playlistQuery.data}
					tracks={tracks}
					onPlay={play}
					onShuffle={shuffle}
					onSelectTrack={(track) => void selectTrack(track)}
				/>
				<EditPlaylistDialog
					playlist={playlistQuery.data}
					open={editOpen}
					onOpenChange={setEditOpen}
					pending={editPlaylist.isPending}
					error={
						editPlaylist.error instanceof Error
							? editPlaylist.error.message
							: undefined
					}
					onSubmit={(values) => {
						void editPlaylist
							.mutateAsync({
								name: values.name,
								description: values.description,
							})
							.then(() => setEditOpen(false))
							.catch(() => undefined);
					}}
				/>
				<AddTracksDialog
					open={addOpen}
					onOpenChange={setAddOpen}
					existingTrackIds={existingTrackIds}
					onAdd={submitTracks}
					isAdding={addTracks.isPending}
					error={
						addTracks.error instanceof Error
							? addTracks.error.message
							: undefined
					}
				/>
			</PageContainer>
		</>
	);
}
