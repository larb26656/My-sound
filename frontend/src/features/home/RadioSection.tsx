import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { SectionHeader } from "#/components/SectionHeader";
import { Button, buttonVariants } from "#/components/ui/button";
import { RadioStationRow } from "#/features/radio/RadioStationRow";
import type { RadioStation } from "#/lib/api/radio";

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
					<ul aria-hidden="true" className="space-y-2">
						{["one", "two", "three", "four"].map((i) => (
							<RadioStationRow.Skeleton key={i} playOnly />
						))}
					</ul>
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
				<ul className="space-y-2">
					{stations.map((station) => (
						<RadioStationRow
							key={station.id}
							station={station}
							onPlay={onPlay}
							playOnly
						/>
					))}
				</ul>
			)}
		</section>
	);
}
