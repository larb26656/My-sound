import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useRef, useState } from "react";
import { AppLogo } from "#/components/AppLogo";
import { AppBar } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { PageContainer } from "#/components/layout/PageContainer";
import { CreateRadioStationDialog } from "#/features/radio/CreateRadioStationDialog";
import { CreateTrackDialog } from "#/features/tracks/CreateTrackDialog";
import { useCollections, useRadioStations, useTracks } from "#/hooks/queries";
import { useCreatePlaylist, usePlaylists } from "#/hooks/queries/usePlaylists";
import { uploadCover } from "#/lib/api/covers";
import type { CreatePlaylistInput } from "#/lib/api/playlists";
import { playlistKeys } from "#/lib/query-keys";
import { usePlayerStore } from "#/stores/player";
import { CollectionSection } from "./CollectionSection";
import { CreatePlaylistDialog } from "./CreatePlaylistDialog";
import { CustomizeHome } from "./CustomizeHome";
import { useHomeStore } from "./homeStore";
import { PlaylistSection } from "./PlaylistSection";
import { RadioSection } from "./RadioSection";
import { RecentSoundsSection } from "./RecentSoundsSection";

export function HomePage() {
  const preferences = useHomeStore((state) => state.preferences);
  const [createOpen, setCreateOpen] = useState(false);
  const [trackOpen, setTrackOpen] = useState(false);
  const [radioOpen, setRadioOpen] = useState(false);
  const [coverError, setCoverError] = useState<string>();
  const [uploading, setUploading] = useState(false);
  const createdID = useRef<string | undefined>(undefined);
  const client = useQueryClient();
  const tracksQuery = useTracks(30);
  const collectionsQuery = useCollections();
  const playlistsQuery = usePlaylists();
  const radioQuery = useRadioStations(4);
  const createPlaylist = useCreatePlaylist();
  const navigate = useNavigate();
  const selectTrack = usePlayerStore((state) => state.selectTrack);
  const selectRadioStation = usePlayerStore(
    (state) => state.selectRadioStation,
  );
  const tracks = tracksQuery.data?.pages.flatMap((page) => page.tracks) ?? [];
  const recentSounds = tracks.slice(0, 4);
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
    <div className="bg-background">
      <AppBar
        persistent
        className="bg-background/90 backdrop-blur md:hidden"
        left={<AppMenuButton />}
        right={<CustomizeHome />}
      />
      <PageContainer className="space-y-9 pt-4 sm:pt-6">
        <div className="hidden justify-end md:flex">
          <CustomizeHome />
        </div>
        {preferences
          .filter((item) => item.visible)
          .map(({ id }) => {
            const sections = {
              recent: (
                <RecentSoundsSection
                  sounds={recentSounds}
                  isPending={tracksQuery.isPending}
                  isError={tracksQuery.isError && !tracksQuery.data}
                  onRetry={() => void tracksQuery.refetch()}
                  onSelect={(track) => void selectTrack(track)}
                  onCreate={() => setTrackOpen(true)}
                />
              ),
              radio: (
                <RadioSection
                  stations={
                    radioQuery.data?.pages
                      .flatMap((page) => page.stations)
                      .slice(0, 4) ?? []
                  }
                  isPending={radioQuery.isPending}
                  isError={radioQuery.isError && !radioQuery.data}
                  onRetry={() => void radioQuery.refetch()}
                  onPlay={selectRadioStation}
                  onCreate={() => setRadioOpen(true)}
                />
              ),
              playlists: (
                <PlaylistSection
                  playlists={playlistsQuery.data ?? []}
                  isPending={playlistsQuery.isPending}
                  isError={playlistsQuery.isError && !playlistsQuery.data}
                  onRetry={() => void playlistsQuery.refetch()}
                  onCreate={() => setCreateOpen(true)}
                />
              ),
              collections: (
                <CollectionSection
                  collections={collectionsQuery.data ?? []}
                  isPending={collectionsQuery.isPending}
                  isError={collectionsQuery.isError && !collectionsQuery.data}
                  onRetry={() => void collectionsQuery.refetch()}
                />
              ),
            };
            return <div key={id}>{sections[id]}</div>;
          })}
      </PageContainer>
      <CreateTrackDialog open={trackOpen} onOpenChange={setTrackOpen} />
      <CreateRadioStationDialog open={radioOpen} onOpenChange={setRadioOpen} />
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
