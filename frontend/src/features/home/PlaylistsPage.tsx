import { useQueryClient } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { useRef, useState } from "react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { PageContainer } from "#/components/layout/PageContainer";
import { Button } from "#/components/ui/button";
import { useCreatePlaylist, usePlaylists } from "#/hooks/queries/usePlaylists";
import { uploadCover } from "#/lib/api/covers";
import type { CreatePlaylistInput } from "#/lib/api/playlists";
import { playlistKeys } from "#/lib/query-keys";
import { CreatePlaylistDialog } from "./CreatePlaylistDialog";
import { PlaylistRow } from "./PlaylistRow";

export function PlaylistsPage() {
  const [createOpen, setCreateOpen] = useState(false);
  const [coverError, setCoverError] = useState<string>();
  const [uploading, setUploading] = useState(false);
  const createdID = useRef<string | undefined>(undefined);
  const client = useQueryClient();
  const playlistsQuery = usePlaylists();
  const createPlaylist = useCreatePlaylist();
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
      <PageContainer>
        {playlistsQuery.isPending ? (
          <p className="text-sm text-muted-foreground">Loading playlists...</p>
        ) : playlistsQuery.isError ? (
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
        ) : playlistsQuery.data.length === 0 ? (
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
          <ul className="grid gap-2 sm:grid-cols-2">
            {playlistsQuery.data.map((playlist, index) => (
              <PlaylistRow key={playlist.id ?? index} playlist={playlist} />
            ))}
          </ul>
        )}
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
    </>
  );
}
