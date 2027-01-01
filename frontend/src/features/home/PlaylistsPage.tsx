import { useQueryClient } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import type { ReactNode } from "react";
import { useRef, useState } from "react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { InfiniteScroll, nextPageQuery } from "#/components/InfiniteScroll";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { PageContainer } from "#/components/layout/PageContainer";
import { Button } from "#/components/ui/button";
import { LibraryPanel } from "#/features/library/LibraryPanel";
import { useCreatePlaylist, usePlaylists } from "#/hooks/queries/usePlaylists";
import { uploadCover } from "#/lib/api/covers";
import type { CreatePlaylistInput } from "#/lib/api/playlists";
import { playlistKeys } from "#/lib/query-keys";
import { CreatePlaylistDialog } from "./CreatePlaylistDialog";
import { PlaylistRow } from "./PlaylistRow";

export function PlaylistsPage({
	libraryTabs,
}: {
	libraryTabs?: ReactNode;
} = {}) {
	const [createOpen, setCreateOpen] = useState(false);
	const [coverError, setCoverError] = useState<string>();
	const [uploading, setUploading] = useState(false);
	const createdID = useRef<string | undefined>(undefined);
	const client = useQueryClient();
	const playlistsQuery = usePlaylists();
	const createPlaylist = useCreatePlaylist();
	const playlists =
		playlistsQuery.data?.pages.flatMap((page) => page.playlists) ?? [];
	const createError =
		coverError ??
		(createPlaylist.error instanceof Error
			? createPlaylist.error.message
			: undefined);

	async function submitPlaylist(values: CreatePlaylistInput, cover?: File) {
		const payload = values.description ? values : { name: values.name };
		setCoverError(undefined);
		setUploading(true);
		try {
			if (!createdID.current) {
				const playlist = await createPlaylist.mutateAsync(payload);
				if (!playlist.id) throw new Error("Playlist was created without an ID");
				createdID.current = playlist.id;
			}
			if (cover) await uploadCover("playlists", createdID.current, cover);
			await client.invalidateQueries({ queryKey: playlistKeys.all });
			createdID.current = undefined;
			setCreateOpen(false);
		} catch (caught) {
			setCoverError(
				caught instanceof Error ? caught.message : "Could not create playlist",
			);
		} finally {
			setUploading(false);
		}
	}

	return (
		<>
			<AppBar
				title="Playlists"
				persistent
				left={<AppMenuButton />}
				right={
					<AppBarButton
						aria-label="Create playlist"
						onClick={() => setCreateOpen(true)}
					>
						<Plus />
					</AppBarButton>
				}
			/>
			{libraryTabs}
			<LibraryPanel value="playlists" enabled={!!libraryTabs}>
				<PageContainer>
					{playlistsQuery.isPending ? (
						<div>
							<output className="sr-only">Loading playlists...</output>
							<ul aria-hidden="true" className="space-y-2">
								{["one", "two", "three", "four", "five", "six"].map((i) => (
									<PlaylistRow.Skeleton key={i} />
								))}
							</ul>
						</div>
					) : !playlistsQuery.data ? (
						<ErrorState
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
						<EmptyState
							title="No playlists yet"
							description="Create one to start collecting tracks."
							action={
								<Button onClick={() => setCreateOpen(true)}>
									Create playlist
								</Button>
							}
						/>
					) : (
						<InfiniteScroll next={nextPageQuery(playlistsQuery)}>
							<ul className="grid gap-2 sm:grid-cols-2">
								{playlists.map((playlist, index) => (
									<PlaylistRow key={playlist.id ?? index} playlist={playlist} />
								))}
							</ul>
						</InfiniteScroll>
					)}
				</PageContainer>
			</LibraryPanel>
			<CreatePlaylistDialog
				open={createOpen}
				onOpenChange={(open) => {
					if (!open) createdID.current = undefined;
					setCreateOpen(open);
				}}
				onSubmit={(values, cover) => void submitPlaylist(values, cover)}
				isSubmitting={createPlaylist.isPending || uploading}
				error={createError}
			/>
		</>
	);
}
