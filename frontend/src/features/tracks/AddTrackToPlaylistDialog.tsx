import { useState } from "react";
import { ErrorState } from "#/components/ErrorState";
import { InfiniteScroll, nextPageQuery } from "#/components/InfiniteScroll";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { PlaylistRow } from "#/features/home/PlaylistRow";
import {
	useAddTrackToPlaylist,
	usePlaylists,
} from "#/hooks/queries/usePlaylists";
import type { Track } from "#/lib/api/tracks";

export function AddTrackToPlaylistDialog({
	track,
	open,
	onOpenChange,
}: {
	track?: Track;
	open: boolean;
	onOpenChange: (open: boolean) => void;
}) {
	const playlistsQuery = usePlaylists();
	const addTrack = useAddTrackToPlaylist();
	const [listRoot, setListRoot] = useState<HTMLDivElement | null>(null);
	const playlists =
		playlistsQuery.data?.pages.flatMap((page) => page.playlists) ?? [];
	const addTo = (playlistId: string) => {
		if (!track?.id) return;
		void addTrack
			.mutateAsync({ playlistId, trackId: track.id })
			.then(() => onOpenChange(false))
			.catch(() => undefined);
	};

	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Add track to playlist</DialogTitle>
					<DialogDescription>
						Choose where to add {track?.title || "this track"}.
					</DialogDescription>
				</DialogHeader>
				<div ref={setListRoot} className="max-h-72 space-y-1 overflow-y-auto">
					{playlistsQuery.isPending ? (
						<div>
							<output className="sr-only">Loading playlists...</output>
							<ul aria-hidden="true" className="space-y-2 p-3">
								{["one", "two", "three", "four"].map((i) => (
									<PlaylistRow.Skeleton key={i} />
								))}
							</ul>
						</div>
					) : !playlistsQuery.data ? (
						<ErrorState
							size="compact"
							error={playlistsQuery.error}
							title="Could not load playlists"
							message="Please try again."
							action={
								<Button
									variant="outline"
									onClick={() => void playlistsQuery.refetch()}
								>
									Try again
								</Button>
							}
						/>
					) : playlists.length === 0 ? (
						<p className="p-3 text-sm text-muted-foreground">
							Create a playlist first, then add this track.
						</p>
					) : (
						<InfiniteScroll
							root={listRoot}
							next={nextPageQuery(playlistsQuery)}
						>
							<ul className="space-y-1">
								{playlists.map(
									(playlist) =>
										playlist.id && (
											<li key={playlist.id}>
												<Button
													type="button"
													variant="ghost"
													className="h-auto w-full justify-start px-3 py-2 text-left"
													disabled={addTrack.isPending}
													onClick={() => addTo(playlist.id ?? "")}
												>
													<span className="min-w-0">
														<span className="block truncate">
															{playlist.name || "Untitled playlist"}
														</span>
														{playlist.description && (
															<span className="block truncate text-xs font-normal text-muted-foreground">
																{playlist.description}
															</span>
														)}
													</span>
												</Button>
											</li>
										),
								)}
							</ul>
						</InfiniteScroll>
					)}
				</div>
				{addTrack.isError && (
					<p role="alert" className="text-sm text-destructive">
						{addTrack.error.message}
					</p>
				)}
			</DialogContent>
		</Dialog>
	);
}
