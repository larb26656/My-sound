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
}: {
	stations: RadioStation[];
	isPending: boolean;
	isError: boolean;
	onRetry: () => void;
	onPlay: (station: RadioStation) => void;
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
				<p className="text-sm text-muted-foreground">
					Loading radio stations...
				</p>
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
					action={
						<Link to="/radio" className={buttonVariants()}>
							Go to radio
						</Link>
					}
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
