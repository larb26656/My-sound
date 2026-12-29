import { Plus } from "lucide-react";
import { useState } from "react";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { useCreatePlaylist, usePlaylists } from "#/hooks/queries/usePlaylists";
import type { CreatePlaylistInput } from "#/lib/api/playlists";
import { CreatePlaylistDialog } from "./CreatePlaylistDialog";
import { PlaylistCard } from "./PlaylistCard";

const artStyles = ["road", "cloud", "water", "moon", "wave", "glow", "dawn"];

export function PlaylistsPage() {
	const [createOpen, setCreateOpen] = useState(false);
	const playlistsQuery = usePlaylists();
	const createPlaylist = useCreatePlaylist();
	const createError =
		createPlaylist.error instanceof Error
			? createPlaylist.error.message
			: undefined;

	function submitPlaylist(values: CreatePlaylistInput) {
		const payload = values.description ? values : { name: values.name };
		void createPlaylist.mutateAsync(payload).then(() => {
			setCreateOpen(false);
		});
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
			<main className="mx-auto min-h-screen max-w-5xl space-y-6 bg-background px-4 pb-36 pt-3 sm:px-6 sm:pt-5 md:px-8 md:py-10">
				{playlistsQuery.isPending ? (
					<p className="text-sm text-muted-foreground">Loading playlists...</p>
				) : playlistsQuery.isError ? (
					<p role="alert" className="text-sm text-destructive">
						Could not load playlists.
					</p>
				) : playlistsQuery.data.length === 0 ? (
					<div className="rounded-2xl border border-dashed p-8 text-center">
						<p className="text-sm text-muted-foreground">
							No playlists yet. Create one to start collecting tracks.
						</p>
					</div>
				) : (
					<ul className="grid gap-2 sm:grid-cols-2">
						{playlistsQuery.data.map((playlist, index) => (
							<PlaylistCard
								key={playlist.id ?? index}
								playlist={playlist}
								art={artStyles[index % artStyles.length]}
							/>
						))}
					</ul>
				)}
			</main>
			<CreatePlaylistDialog
				open={createOpen}
				onOpenChange={setCreateOpen}
				onSubmit={submitPlaylist}
				isSubmitting={createPlaylist.isPending}
				error={createError}
			/>
		</>
	);
}
