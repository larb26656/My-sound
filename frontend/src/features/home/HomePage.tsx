import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Search } from "lucide-react";
import { useMemo, useRef, useState } from "react";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { PageContainer } from "#/components/layout/PageContainer";
import { Input } from "#/components/ui/input";
import { useTracks } from "#/hooks/queries";
import { useCreatePlaylist, usePlaylists } from "#/hooks/queries/usePlaylists";
import { uploadCover } from "#/lib/api/covers";
import type { CreatePlaylistInput } from "#/lib/api/playlists";
import { playlistKeys } from "#/lib/query-keys";
import { usePlayerStore } from "#/stores/player";
import { CreatePlaylistDialog } from "./CreatePlaylistDialog";
import { PlaylistSection } from "./PlaylistSection";
import { RecentSoundsSection } from "./RecentSoundsSection";

export function HomePage() {
	const [searchOpen, setSearchOpen] = useState(false);
	const [search, setSearch] = useState("");
	const [createOpen, setCreateOpen] = useState(false);
	const [coverError, setCoverError] = useState<string>();
	const [uploading, setUploading] = useState(false);
	const createdID = useRef<string | undefined>(undefined);
	const client = useQueryClient();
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
		coverError ??
		(createPlaylist.error instanceof Error
			? createPlaylist.error.message
			: undefined);
	const submitPlaylist = async (values: CreatePlaylistInput, cover?: File) => {
		const payload = values.description ? values : { name: values.name };
		setCoverError(undefined);
		setUploading(true);
		try {
			if (!createdID.current) {
				const playlist = await createPlaylist.mutateAsync(payload);
				if (!playlist.id) throw new Error("Playlist was created without an ID");
				createdID.current = playlist.id;
			}
			const id = createdID.current;
			if (cover) await uploadCover("playlists", id, cover);
			await client.invalidateQueries({ queryKey: playlistKeys.all });
			createdID.current = undefined;
			setCreateOpen(false);
			if (id)
				void navigate({
					to: "/playlist/$playlistId",
					params: { playlistId: id },
				});
		} catch (caught) {
			setCoverError(
				caught instanceof Error ? caught.message : "Could not create playlist",
			);
		} finally {
			setUploading(false);
		}
	};

	return (
		<div className="min-h-screen bg-background pb-36">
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
			<PageContainer className="space-y-9 pt-4 sm:pt-6">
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
			</PageContainer>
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
		</div>
	);
}
