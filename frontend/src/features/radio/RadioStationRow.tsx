import { Pencil, Play, Radio, Trash2 } from "lucide-react";
import { AlbumArt } from "#/components/AlbumArt";
import { Button } from "#/components/ui/button";
import type { RadioStation } from "#/lib/api/radio";

export function RadioStationRow({
	station,
	onPlay,
	onEdit,
	onDelete,
}: {
	station: RadioStation;
	onPlay: (station: RadioStation) => void;
	onEdit: (station: RadioStation) => void;
	onDelete: (station: RadioStation) => void;
}) {
	return (
		<li className="flex min-h-14 items-center gap-3 sm:gap-4">
			<AlbumArt fallbackIcon={Radio} className="size-11 rounded-[4px]" />
			<div className="min-w-0 flex-1">
				<p className="truncate text-sm font-semibold">{station.name}</p>
				<p className="mt-1 truncate text-sm text-muted-foreground">
					{station.stream_url}
				</p>
			</div>
			<div className="flex shrink-0 items-center sm:gap-1">
				<Button
					variant="ghost"
					size="icon"
					aria-label={`Play ${station.name}`}
					onClick={() => onPlay(station)}
				>
					<Play className="size-4" fill="currentColor" />
				</Button>
				<Button
					variant="ghost"
					size="icon"
					aria-label={`Edit ${station.name}`}
					title="Edit"
					onClick={() => onEdit(station)}
				>
					<Pencil className="size-4" />
				</Button>
				<Button
					variant="ghost"
					size="icon"
					aria-label={`Delete ${station.name}`}
					title="Delete"
					onClick={() => onDelete(station)}
				>
					<Trash2 className="size-4" />
				</Button>
			</div>
		</li>
	);
}
