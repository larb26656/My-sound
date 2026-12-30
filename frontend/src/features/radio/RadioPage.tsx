import { Plus } from "lucide-react";
import { useState } from "react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { PageContainer } from "#/components/layout/PageContainer";
import { Button } from "#/components/ui/button";
import { useRadioStations } from "#/hooks/queries";
import type { RadioStation } from "#/lib/api/radio";
import { usePlayerStore } from "#/stores/player";
import { CreateRadioStationDialog } from "./CreateRadioStationDialog";
import { DeleteRadioStationDialog } from "./DeleteRadioStationDialog";
import { EditRadioStationDialog } from "./EditRadioStationDialog";
import { RadioStationRow } from "./RadioStationRow";

export function RadioPage() {
  const query = useRadioStations();
  const selectRadioStation = usePlayerStore(
    (state) => state.selectRadioStation,
  );
  const [createOpen, setCreateOpen] = useState(false);
  const [stationToEdit, setStationToEdit] = useState<RadioStation>();
  const [stationToDelete, setStationToDelete] = useState<RadioStation>();
  const stations = query.data?.pages.flatMap((page) => page.stations) ?? [];

  return (
    <>
      <AppBar
        title="Radio"
        persistent
        left={<AppMenuButton />}
        right={
          <AppBarButton
            aria-label="Add radio station"
            title="Add radio station"
            onClick={() => setCreateOpen(true)}
          >
            <Plus />
          </AppBarButton>
        }
      />
      <PageContainer>
        {query.isPending ? (
          <output className="block text-sm text-muted-foreground">
            Loading radio stations...
          </output>
        ) : query.isError && !query.data ? (
          <ErrorState
            error={query.error}
            title="Could not load radio stations"
            message="We could not load your radio stations."
            action={
              <Button variant="outline" onClick={() => void query.refetch()}>
                Try again
              </Button>
            }
          />
        ) : stations.length === 0 ? (
          <EmptyState
            title="No radio stations yet"
            description="Add your first station with a name and a direct stream URL."
            action={
              <Button onClick={() => setCreateOpen(true)}>
                Add your first station
              </Button>
            }
          />
        ) : (
          <>
            <ul className="space-y-2 sm:space-y-1">
              {stations.map((station) => (
                <RadioStationRow
                  key={station.id}
                  station={station}
                  onPlay={selectRadioStation}
                  onEdit={setStationToEdit}
                  onDelete={setStationToDelete}
                />
              ))}
            </ul>
            {query.isFetchNextPageError && (
              <p role="alert" className="text-sm text-destructive">
                Could not load more radio stations. Please try again.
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
      <CreateRadioStationDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
      />
      <EditRadioStationDialog
        station={stationToEdit}
        onClose={() => setStationToEdit(undefined)}
      />
      <DeleteRadioStationDialog
        station={stationToDelete}
        onClose={() => setStationToDelete(undefined)}
      />
    </>
  );
}
