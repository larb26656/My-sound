import { type LucideIcon, Music2 } from "lucide-react";
import { useState } from "react";
import { cn } from "#/lib/utils";

type AlbumArtProps = {
	url?: string | null;
	className?: string;
	/** Shown when there is no image to display. */
	fallbackIcon?: LucideIcon;
};

export function AlbumArt({
	url,
	className,
	fallbackIcon = Music2,
}: AlbumArtProps) {
	const source = url?.trim();

	return (
		<span
			aria-hidden="true"
			className={cn(
				"relative grid shrink-0 place-items-center overflow-hidden bg-muted text-muted-foreground",
				className,
			)}
		>
			<AlbumArtImage key={source} source={source} fallbackIcon={fallbackIcon} />
		</span>
	);
}

function AlbumArtImage({
	source,
	fallbackIcon: FallbackIcon,
}: {
	source?: string;
	fallbackIcon: LucideIcon;
}) {
	const [failed, setFailed] = useState(false);

	if (!source || failed) {
		return <FallbackIcon className="size-2/5" />;
	}

	return (
		<img
			src={source}
			alt=""
			className="absolute inset-0 size-full object-cover"
			onError={() => setFailed(true)}
		/>
	);
}
