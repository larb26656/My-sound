import { useState } from "react";
import { ErrorState } from "#/components/ErrorState";
import { InfiniteScroll, nextPageQuery } from "#/components/InfiniteScroll";
import { AppBar, AppBarBackButton } from "#/components/layout/AppBar";
import { PageContainer } from "#/components/layout/PageContainer";
import { Button } from "#/components/ui/button";
import {
	useAddTracksToPlaylist,
	usePlaylist,
} from "#/hooks/queries/usePlaylists";
import type { PlaylistTrack } from "#/lib/api/playlists";
import type { Track } from "#/lib/api/tracks";
import { usePlayerStore } from "#/stores/player";
import { AddTracksDialog } from "./AddTracksDialog";
import { EditPlaylistDialog } from "./EditPlaylistDialog";
import { PlaylistActions } from "./PlaylistActions";
import { PlaylistDetail } from "./PlaylistDetail";

function playlistTracks(
	pages: { detail: { tracks?: PlaylistTrack[] } }[],
): Track[] {
	return pages.flatMap((page) =>
		(page.detail.tracks ?? []).map((track) => ({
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
		})),
	);
}

export function PlaylistPage({ playlistId }: { playlistId: string }) {
	const [addOpen, setAddOpen] = useState(false);
	const [editOpen, setEditOpen] = useState(false);
	const playlistQuery = usePlaylist(playlistId);
	const addTracks = useAddTracksToPlaylist(playlistId);
	const selectTrack = usePlayerStore((state) => state.selectTrack);
	const playerTrack = usePlayerStore((state) => state.track);
	const playing = usePlayerStore((state) => state.playing);
	const pages = playlistQuery.data?.pages ?? [];
	const playlist = pages[0]?.detail;
	const tracks = playlistTracks(pages);
	const trackCount = playlist?.track_ids?.length ?? tracks.length;

	async function loadAllTracks() {
		let data = playlistQuery.data;
		let hasNext = playlistQuery.hasNextPage;
		while (hasNext) {
			const next = await playlistQuery.fetchNextPage();
			data = next.data;
			hasNext = next.hasNextPage;
		}
		return playlistTracks(data?.pages ?? []);
	}

	const play = () => {
		if (playerTrack && playing) {
			document.querySelector("audio")?.pause();
		} else if (playerTrack) {
			void document.querySelector("audio")?.play();
		} else {
			void loadAllTracks().then((all) => {
				if (all[0]) void selectTrack(all[0]);
			});
		}
	};

	const shuffle = () => {
		void loadAllTracks().then((all) => {
			if (all.length) {
				void selectTrack(all[Math.floor(Math.random() * all.length)]);
			}
		});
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

	if (!playlist) {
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
	const existingTrackIds = playlist.track_ids ?? [];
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
							setEditOpen(true);
						}}
						onAddTracks={() => setAddOpen(true)}
					/>
				}
			/>
			<PageContainer className="py-6">
				<InfiniteScroll next={nextPageQuery(playlistQuery)}>
					<PlaylistDetail
						playlist={playlist}
						tracks={tracks}
						trackCount={trackCount}
						onPlay={play}
						onShuffle={shuffle}
						onSelectTrack={(track) => void selectTrack(track)}
					/>
				</InfiniteScroll>
				{editOpen && (
					<EditPlaylistDialog
						playlist={playlist}
						playlistId={playlistId}
						open={editOpen}
						onOpenChange={setEditOpen}
					/>
				)}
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
