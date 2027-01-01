import { X } from "lucide-react";
import { AlbumArt } from "#/components/AlbumArt";
import { ErrorState } from "#/components/ErrorState";
import { SectionHeader } from "#/components/SectionHeader";
import { Button } from "#/components/ui/button";
import {
	useDiscardPlayback,
	useLatestPlayback,
	useTrack,
} from "#/hooks/queries";
import { playbackErrorMessage } from "#/lib/api/playback";
import type { Track } from "#/lib/api/tracks";

function collectionName(track: Track) {
	return track.collection?.name || track.artist || "Unknown artist";
}

export function ContinueSection({
	onContinue,
}: {
	onContinue: (track: Track) => void;
}) {
	const latest = useLatestPlayback();
	const trackID = latest.data?.trackId ?? "";
	const trackQuery = useTrack(trackID);
	const discard = useDiscardPlayback();
	const progress = latest.data;
	const track = trackQuery.data;
	const duration = track?.duration_seconds ?? 0;
	const position = progress?.positionSeconds ?? 0;
	const finished = duration > 0 && position >= duration;

	if (latest.isPending || (trackID && trackQuery.isPending)) return null;
	if (latest.isError)
		return (
			<section aria-labelledby="continue-heading">
				<SectionHeader
					title="Continue"
					id="continue-heading"
					className="mb-4"
				/>
				<ErrorState
					size="compact"
					error={playbackErrorMessage(latest.error)}
					title="Could not load continue listening"
					message="Please try again."
					action={
						<Button variant="outline" onClick={() => void latest.refetch()}>
							Try again
						</Button>
					}
				/>
			</section>
		);
	if (!progress || !track || position <= 0 || finished) return null;

	const title = track.title || "Untitled track";
	const subtitle = collectionName(track);
	const percent =
		duration > 0 ? Math.min(100, Math.max(0, (position / duration) * 100)) : 0;

	return (
		<section aria-labelledby="continue-heading">
			<SectionHeader title="Continue" id="continue-heading" className="mb-4" />
			<div className="flex items-center gap-2 rounded-lg border border-border/70 bg-card px-2 py-2 text-card-foreground shadow-sm">
				<button
					type="button"
					onClick={() => onContinue(track)}
					className="flex min-w-0 flex-1 items-center gap-3 text-left"
					aria-label={`Continue ${title}`}
				>
					<AlbumArt
						url={track.display_cover_url}
						className="size-12 rounded-md"
					/>
					<span className="min-w-0 flex-1">
						<span className="block truncate text-sm font-semibold">
							{title}
						</span>
						<span className="block truncate text-xs text-muted-foreground">
							{subtitle}
						</span>
						<span className="mt-2 block h-1 overflow-hidden rounded-full bg-muted">
							<span
								className="block h-full rounded-full bg-primary"
								style={{ width: `${percent}%` }}
							/>
						</span>
					</span>
				</button>
				<Button
					type="button"
					variant="ghost"
					size="icon"
					aria-label={`Discard ${title}`}
					disabled={discard.isPending || !track.id}
					onClick={() => {
						if (track.id) discard.mutate(track.id);
					}}
				>
					<X />
				</Button>
			</div>
			{discard.isError && (
				<p role="alert" className="mt-2 text-sm text-destructive">
					Could not discard this item. Please try again.
				</p>
			)}
		</section>
	);
}
