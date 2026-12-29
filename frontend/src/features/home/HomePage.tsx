import { useNavigate } from "@tanstack/react-router";
import { Search } from "lucide-react";
import { useMemo, useState } from "react";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { Input } from "#/components/ui/input";
import { useTracks } from "#/hooks/queries";
import { useCreatePlaylist, usePlaylists } from "#/hooks/queries/usePlaylists";
import type { CreatePlaylistInput } from "#/lib/api/playlists";
import { usePlayerStore } from "#/stores/player";
import { CreatePlaylistDialog } from "./CreatePlaylistDialog";
import { PlaylistSection } from "./PlaylistSection";
import { RecentSoundsSection } from "./RecentSoundsSection";

export function HomePage() {
	const [searchOpen, setSearchOpen] = useState(false);
	const [search, setSearch] = useState("");
	const [createOpen, setCreateOpen] = useState(false);
	const tracksQuery = useTracks(30);
	const playlistsQuery = usePlaylists();
	const createPlaylist = useCreatePlaylist();
	const navigate = useNavigate();
	const selectTrack = usePlayerStore((state) => state.selectTrack);
	const tracks = tracksQuery.data?.pages.flatMap((page) => page.tracks) ?? [];
	const filteredTracks = useMemo(() => {
		const term = search.trim().toLocaleLowerCase();
		return term
			? tracks.filter((track) =>
					`${track.title ?? ""} ${track.artist ?? ""}`
						.toLocaleLowerCase()
						.includes(term),
				)
			: tracks;
	}, [search, tracks]);
	const recentSounds = filteredTracks.slice(0, 4);
	const createError =
		createPlaylist.error instanceof Error
			? createPlaylist.error.message
			: undefined;
	const submitPlaylist = (values: CreatePlaylistInput) => {
		const payload = values.description ? values : { name: values.name };
		void createPlaylist
			.mutateAsync(payload)
			.then((playlist) => {
				setCreateOpen(false);
				if (playlist.id)
					void navigate({
						to: "/playlist/$playlistId",
						params: { playlistId: playlist.id },
					});
			})
			.catch(() => undefined);
	};

	return (
		<div className="mx-auto min-h-screen max-w-5xl bg-background pb-36 md:px-8">
			<AppBar
				title="My sound"
				persistent
				centerTitle
				className="bg-background/90 backdrop-blur md:hidden"
				left={<AppMenuButton />}
				right={
					<AppBarButton
						aria-label={searchOpen ? "Close search" : "Search sounds"}
						onClick={() => {
							setSearchOpen((open) => !open);
							setSearch("");
						}}
					>
						{searchOpen ? (
							<span aria-hidden="true">×</span>
						) : (
							<Search className="size-6" />
						)}
					</AppBarButton>
				}
			/>
			<main className="space-y-9 px-4 pt-4 sm:px-6 sm:pt-6 md:px-0">
				{searchOpen && (
					<Input
						autoFocus
						aria-label="Search sounds"
						placeholder="Search titles or artists"
						value={search}
						onChange={(event) => setSearch(event.target.value)}
						className="rounded-xl"
					/>
				)}
				<RecentSoundsSection
					sounds={recentSounds}
					isPending={tracksQuery.isPending}
					isError={tracksQuery.isError}
					onSelect={(track) => void selectTrack(track)}
				/>
				<PlaylistSection
					playlists={playlistsQuery.data ?? []}
					isPending={playlistsQuery.isPending}
					isError={playlistsQuery.isError}
					onCreate={() => setCreateOpen(true)}
				/>
			</main>
			<CreatePlaylistDialog
				open={createOpen}
				onOpenChange={setCreateOpen}
				onSubmit={submitPlaylist}
				isSubmitting={createPlaylist.isPending}
				error={createError}
			/>
		</div>
	);
}
