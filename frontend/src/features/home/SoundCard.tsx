import { AlbumArt } from "#/components/AlbumArt";
import type { Track } from "#/lib/api/tracks";
import { SoundCardSkeleton } from "./SoundCard.Skeleton";

type SoundCardProps = {
	sound: Track;
	onSelect: (sound: Track) => void;
};

export function SoundCard({ sound, onSelect }: SoundCardProps) {
	return (
		<button
			type="button"
			onClick={() => onSelect(sound)}
			className="w-[clamp(8.5rem,34vw,10rem)] shrink-0 text-left"
		>
			<AlbumArt
				url={sound.display_cover_url}
				className="aspect-square w-full rounded-lg shadow-md"
			/>
			<h3 className="mt-4 truncate font-semibold">
				{sound.title || "Untitled track"}
			</h3>
			<p className="text-sm text-muted-foreground">
				{sound.artist || "Unknown artist"}
			</p>
		</button>
	);
}

SoundCard.Skeleton = SoundCardSkeleton;
