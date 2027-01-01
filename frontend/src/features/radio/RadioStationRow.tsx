import { Image, Pencil, Play, Radio, Trash2 } from "lucide-react";
import { AdaptiveMenu } from "#/components/AdaptiveMenu";
import { AlbumArt } from "#/components/AlbumArt";
import { Button } from "#/components/ui/button";
import type { RadioStation } from "#/lib/api/radio";
import { RadioStationRowSkeleton } from "./RadioStationRow.Skeleton";

type RadioStationRowProps = {
	station: RadioStation;
	onPlay: (station: RadioStation) => void;
} & (
	| { playOnly: true; onEdit?: never; onDelete?: never }
	| {
			playOnly?: false;
			onEdit: (station: RadioStation) => void;
			onEditCover: (station: RadioStation) => void;
			onDelete: (station: RadioStation) => void;
	  }
);
export function RadioStationRow(props: RadioStationRowProps) {
	const { station, onPlay } = props;
	return (
		<li className="flex min-h-14 items-center gap-3 rounded-xl p-1.5 transition-colors hover:bg-muted sm:gap-4">
			<AlbumArt
				url={station.cover_url}
				fallbackIcon={Radio}
				className="size-11 rounded-[4px]"
			/>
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
				{!props.playOnly && (
					<AdaptiveMenu
						label={`Options for ${station.name}`}
						title={station.name}
						actions={[
							{
								label: "Edit station",
								icon: Pencil,
								onSelect: () => props.onEdit(station),
							},
							{
								label: "Edit cover",
								icon: Image,
								onSelect: () => props.onEditCover(station),
							},
							{
								label: "Delete station",
								icon: Trash2,
								onSelect: () => props.onDelete(station),
								destructive: true,
							},
						]}
					/>
				)}
			</div>
		</li>
	);
}

RadioStationRow.Skeleton = RadioStationRowSkeleton;
