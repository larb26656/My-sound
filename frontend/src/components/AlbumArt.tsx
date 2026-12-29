import { Music2 } from "lucide-react";
import { useState } from "react";
import { cn } from "#/lib/utils";

type AlbumArtProps = {
	url?: string | null;
	className?: string;
};

export function AlbumArt({ url, className }: AlbumArtProps) {
	const source = url?.trim();

	return (
		<span
			aria-hidden="true"
			className={cn(
				"relative grid shrink-0 place-items-center overflow-hidden bg-muted text-muted-foreground",
				className,
			)}
		>
			<AlbumArtImage key={source} source={source} />
		</span>
	);
}

function AlbumArtImage({ source }: { source?: string }) {
	const [failed, setFailed] = useState(false);

	if (!source || failed) {
		return <Music2 className="size-2/5" />;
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
