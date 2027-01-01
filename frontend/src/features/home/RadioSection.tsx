import { Link } from "@tanstack/react-router";
import { ChevronRight, Radio } from "lucide-react";
import { AlbumArt } from "#/components/AlbumArt";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { SectionHeader } from "#/components/SectionHeader";
import { Button, buttonVariants } from "#/components/ui/button";
import type { RadioStation } from "#/lib/api/radio";
import {
	MediaCard,
	mediaCardArtClassName,
	mediaCardClassName,
	mediaCardListClassName,
} from "./MediaCard";

export function RadioSection({
	stations,
	isPending,
	isError,
	onRetry,
	onPlay,
	onCreate,
}: {
	stations: RadioStation[];
	isPending: boolean;
	isError: boolean;
	onRetry: () => void;
	onPlay: (station: RadioStation) => void;
	onCreate: () => void;
}) {
	return (
		<section aria-labelledby="radio-heading">
			<SectionHeader
				title="Radio"
				id="radio-heading"
				action={
					<Link
						to="/radio"
						aria-label="View all radio stations"
						className={buttonVariants({ variant: "ghost", size: "icon" })}
					>
						<ChevronRight />
					</Link>
				}
			/>
			{isPending ? (
				<div>
					<output className="sr-only">Loading radio stations...</output>
					<div aria-hidden="true" className={mediaCardListClassName}>
						{["one", "two", "three", "four"].map((i) => (
							<MediaCard.Skeleton key={i} />
						))}
					</div>
				</div>
			) : isError ? (
				<ErrorState
					size="compact"
					error="Could not load radio stations."
					title="Could not load radio stations"
					message="Please try again."
					action={
						<Button variant="outline" onClick={onRetry}>
							Try again
						</Button>
					}
				/>
			) : stations.length === 0 ? (
				<EmptyState
					size="compact"
					title="No radio stations yet"
					description="Add a station to start listening."
					action={<Button onClick={onCreate}>Add station</Button>}
				/>
			) : (
				<div className={mediaCardListClassName}>
					{stations.map((station) => (
						<button
							key={station.id}
							type="button"
							aria-label={`Play ${station.name}`}
							onClick={() => onPlay(station)}
							className={mediaCardClassName}
						>
							<MediaCard
								art={
									<AlbumArt
										url={station.cover_url}
										fallbackIcon={Radio}
										className={mediaCardArtClassName}
									/>
								}
								title={station.name}
								subtitle={station.stream_url}
							/>
						</button>
					))}
				</div>
			)}
		</section>
	);
}
