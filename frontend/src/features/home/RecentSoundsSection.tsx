import type { Track } from "#/lib/api/tracks";
import { ChevronRight } from "lucide-react";
import { Link } from "@tanstack/react-router";
import { SectionHeader } from "#/components/SectionHeader";
import { buttonVariants } from "#/components/ui/button";
import { SoundCard } from "./SoundCard";

type RecentSoundsSectionProps = {
	sounds: Track[];
	isPending: boolean;
	isError: boolean;
	onSelect: (sound: Track) => void;
};

const artStyles = ["moon", "wave", "glow", "dawn", "road", "cloud", "water"];

export function RecentSoundsSection({
	sounds,
	isPending,
	isError,
	onSelect,
}: RecentSoundsSectionProps) {
	return (
		<section aria-labelledby="recent-sounds-heading">
			<SectionHeader
				title="Recent Sounds"
				id="recent-sounds-heading"
				className="mb-4"
				action={
					<Link
						to="/tracks"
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
				<p role="alert" className="text-sm text-destructive">
					Could not load sounds.
				</p>
			) : sounds.length === 0 ? (
				<p className="text-sm text-muted-foreground">No sounds found.</p>
			) : (
				<div className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-2 sm:-mx-6 sm:px-6 md:mx-0 md:px-0">
					{sounds.map((sound, index) => (
						<SoundCard
							key={sound.id ?? index}
							sound={sound}
							art={artStyles[index % artStyles.length]}
							onSelect={onSelect}
						/>
					))}
				</div>
			)}
		</section>
	);
}
