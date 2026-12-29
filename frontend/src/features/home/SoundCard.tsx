import type { Track } from "#/lib/api/tracks";

type SoundCardProps = {
	sound: Track;
	art: string;
	onSelect: (sound: Track) => void;
};

export function SoundCard({ sound, art, onSelect }: SoundCardProps) {
	return (
		<button
			type="button"
			onClick={() => onSelect(sound)}
			className="w-[clamp(8.5rem,34vw,10rem)] shrink-0 text-left"
		>
			<div
				aria-hidden="true"
				className={`home-art home-art-${art} aspect-square w-full rounded-2xl shadow-md`}
			>
				{sound.cover_url && (
					<img
						src={sound.cover_url}
						alt=""
						className="absolute inset-0 size-full rounded-2xl object-cover"
					/>
				)}
			</div>
			<h3 className="mt-2 truncate font-semibold">
				{sound.title || "Untitled track"}
			</h3>
			<p className="text-sm text-muted-foreground">
				{sound.artist || "Unknown artist"}
			</p>
		</button>
	);
}
