import { Plus } from "lucide-react";
import { useState } from "react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { PageContainer } from "#/components/layout/PageContainer";
import { Button } from "#/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "#/components/ui/dialog";
import { useDeleteTrack, useEditTrack, useTracks } from "#/hooks/queries";
import type { Track } from "#/lib/api/tracks";
import { usePlayerStore } from "#/stores/player";
import { AddTrackToPlaylistDialog } from "./AddTrackToPlaylistDialog";
import { CreateTrackDialog } from "./CreateTrackDialog";
import { EditTrackDialog } from "./EditTrackDialog";
import { TrackListItem } from "./TrackListItem";

export function TracksPage() {
  const query = useTracks();
  const selectTrack = usePlayerStore((state) => state.selectTrack);
  const [trackToAdd, setTrackToAdd] = useState<Track | undefined>();
  const [createOpen, setCreateOpen] = useState(false);
  const [trackToEdit, setTrackToEdit] = useState<Track | undefined>();
  const [trackToDelete, setTrackToDelete] = useState<Track | undefined>();
  const editTrack = useEditTrack();
  const deleteTrack = useDeleteTrack();
  const tracks = query.data?.pages.flatMap((page) => page.tracks) ?? [];

  return (
    <>
      <AppBar
        title="Tracks"
        persistent
        left={<AppMenuButton />}
        right={
          <AppBarButton
            aria-label="Add Track"
            onClick={() => setCreateOpen(true)}
          >
            <Plus />
          </AppBarButton>
        }
      />
      <PageContainer>
        {query.isPending ? (
          <output className="block text-sm text-muted-foreground">
            Loading tracks...
          </output>
        ) : query.isError && !query.data ? (
          <ErrorState
            error={query.error}
            title="Could not load tracks"
            message="We could not load your tracks."
            action={
              <Button variant="outline" onClick={() => void query.refetch()}>
                Try again
              </Button>
            }
          />
        ) : tracks.length === 0 ? (
          <EmptyState
            title="No tracks yet"
            description="Tracks will appear here when they are available."
          />
        ) : (
          <>
            <ul className="space-y-2 sm:space-y-1">
              {tracks.map((track, index) => (
                <TrackListItem
                  key={track.id ?? `missing-id-${index}`}
                  track={track}
                  onPlay={(selectedTrack) => void selectTrack(selectedTrack)}
                  onEdit={setTrackToEdit}
                  onDelete={setTrackToDelete}
                  onAddToPlaylist={setTrackToAdd}
                />
              ))}
            </ul>
            {query.isFetchNextPageError && (
              <p role="alert" className="text-sm text-destructive">
                Could not load more tracks. Please try again.
              </p>
            )}
            {query.hasNextPage && (
              <Button
                variant="outline"
                disabled={query.isFetchingNextPage}
                onClick={() => void query.fetchNextPage()}
              >
                {query.isFetchingNextPage ? "Loading..." : "Load more"}
              </Button>
            )}
          </>
        )}
      </PageContainer>
      <AddTrackToPlaylistDialog
        track={trackToAdd}
        open={!!trackToAdd}
        onOpenChange={(open) => {
          if (!open) setTrackToAdd(undefined);
        }}
      />
      <CreateTrackDialog open={createOpen} onOpenChange={setCreateOpen} />
      <EditTrackDialog
        track={
          // Prefer live data so cover edits show up in the open dialog.
          trackToEdit &&
          (tracks.find((track) => track.id === trackToEdit.id) ?? trackToEdit)
        }
        open={!!trackToEdit}
        pending={editTrack.isPending}
        error={editTrack.isError ? editTrack.error.message : undefined}
        onOpenChange={(open) => {
          if (!open) {
            setTrackToEdit(undefined);
            editTrack.reset();
          }
        }}
        onSubmit={(values) => {
          if (!trackToEdit?.id) return;
          void editTrack
            .mutateAsync({ id: trackToEdit.id, values })
            .then(() => setTrackToEdit(undefined));
        }}
      />
      <Dialog
        open={!!trackToDelete}
        onOpenChange={(open) => {
          if (!open) {
            setTrackToDelete(undefined);
            deleteTrack.reset();
          }
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete track?</DialogTitle>
            <DialogDescription>
              “{trackToDelete?.title}” will be deleted from your library and
              removed from every playlist.
            </DialogDescription>
          </DialogHeader>
          {deleteTrack.isError && (
            <p role="alert" className="text-sm text-destructive">
              {deleteTrack.error.message}
            </p>
          )}
          <DialogFooter>
            <Button
              variant="outline"
              disabled={deleteTrack.isPending}
              onClick={() => setTrackToDelete(undefined)}
            >
              Cancel
            </Button>
            <Button
              variant="destructive"
              disabled={deleteTrack.isPending}
              onClick={() => {
                if (!trackToDelete?.id) return;
                void deleteTrack
                  .mutateAsync(trackToDelete.id)
                  .then(() => setTrackToDelete(undefined));
              }}
            >
              {deleteTrack.isPending ? "Deleting..." : "Delete track"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
