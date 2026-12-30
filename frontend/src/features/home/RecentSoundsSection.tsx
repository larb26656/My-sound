import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { ErrorState } from "#/components/ErrorState";
import { SectionHeader } from "#/components/SectionHeader";
import { Button, buttonVariants } from "#/components/ui/button";
import type { Track } from "#/lib/api/tracks";
import { SoundCard } from "./SoundCard";

type RecentSoundsSectionProps = {
  sounds: Track[];
  isPending: boolean;
  isError: boolean;
  onRetry: () => void;
  onSelect: (sound: Track) => void;
};

export function RecentSoundsSection({
  sounds,
  isPending,
  isError,
  onRetry,
  onSelect,
}: RecentSoundsSectionProps) {
  return (
    <section aria-labelledby="recent-sounds-heading">
      <SectionHeader
        title="Recent Tracks"
        id="recent-sounds-heading"
        className="mb-4"
        action={
          <Link
            to="/library"
            search={{ tab: "tracks" }}
            aria-label="View all tracks"
            className={buttonVariants({ variant: "ghost", size: "icon" })}
          >
            <ChevronRight />
          </Link>
        }
      />
      {isPending ? (
        <p className="text-sm text-muted-foreground">Loading sounds...</p>
      ) : isError ? (
        <ErrorState
          size="compact"
          error="Could not load sounds."
          title="Could not load sounds"
          message="Please try again."
          action={
            <Button variant="outline" onClick={onRetry}>
              Try again
            </Button>
          }
        />
      ) : sounds.length === 0 ? (
        <p className="text-sm text-muted-foreground">No sounds found.</p>
      ) : (
        <div className="-mx-4 flex gap-4 overflow-x-auto px-4 pb-2 sm:-mx-6 sm:px-6 md:mx-0 md:px-0">
          {sounds.map((sound, index) => (
            <SoundCard
              key={sound.id ?? index}
              sound={sound}
              onSelect={onSelect}
            />
          ))}
        </div>
      )}
    </section>
  );
}
