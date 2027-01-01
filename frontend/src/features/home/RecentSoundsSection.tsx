import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { AlbumArt } from "#/components/AlbumArt";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { SectionHeader } from "#/components/SectionHeader";
import { Button, buttonVariants } from "#/components/ui/button";
import type { Track } from "#/lib/api/tracks";
import {
	MediaCard,
	mediaCardArtClassName,
	mediaCardClassName,
	mediaCardListClassName,
} from "./MediaCard";

type RecentSoundsSectionProps = {
	sounds: Track[];
	isPending: boolean;
	isError: boolean;
	onRetry: () => void;
	onSelect: (sound: Track) => void;
	onCreate: () => void;
};

export function RecentSoundsSection({
	sounds,
	isPending,
	isError,
	onRetry,
	onSelect,
	onCreate,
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
				<div>
					<output className="sr-only">Loading sounds...</output>
					<div
						aria-hidden="true"
						className="-mx-4 flex gap-4 overflow-hidden px-4 pb-2 sm:-mx-6 sm:px-6 md:mx-0 md:px-0"
					>
						{["one", "two", "three", "four"].map((i) => (
							<MediaCard.Skeleton key={i} />
						))}
					</div>
				</div>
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
				<EmptyState
					size="compact"
					title="No tracks yet"
					description="Add a track to start listening."
					action={<Button onClick={onCreate}>Add track</Button>}
				/>
			) : (
				<div className={mediaCardListClassName}>
					{sounds.map((sound, index) => (
						<button
							key={sound.id ?? index}
							type="button"
							onClick={() => onSelect(sound)}
							className={mediaCardClassName}
						>
							<MediaCard
								art={
									<AlbumArt
										url={sound.display_cover_url}
										className={mediaCardArtClassName}
									/>
								}
								title={sound.title || "Untitled track"}
								subtitle={sound.artist || "Unknown artist"}
							/>
						</button>
					))}
				</div>
			)}
		</section>
	);
}
