import { FileText, ListPlus, Pencil, Play, Trash2 } from "lucide-react";
import { useState } from "react";
import { AdaptiveMenu } from "#/components/AdaptiveMenu";
import { AlbumArt } from "#/components/AlbumArt";
import { Button } from "#/components/ui/button";
import { DrawerTitle } from "#/components/ui/drawer";
import type { Track } from "#/lib/api/tracks";
import { TrackNoteDialog } from "./TrackNoteDialog";
import { TrackRow } from "./TrackRow";

type TrackListItemProps = {
	track: Track;
	onPlay: (track: Track) => void;
	onEdit: (track: Track) => void;
	onDelete: (track: Track) => void;
	onAddToPlaylist: (track: Track) => void;
};
export function TrackListItem({
	track,
	onPlay,
	onEdit,
	onDelete,
	onAddToPlaylist,
}: TrackListItemProps) {
	const [noteOpen, setNoteOpen] = useState(false);
	return (
		<>
			<TrackRow track={track}>
				<Button
					variant="ghost"
					size="icon"
					aria-label={`Play ${track.title || "track"}`}
					disabled={!track.id}
					onClick={() => onPlay(track)}
				>
					<Play className="size-4" fill="currentColor" />
				</Button>
				<AdaptiveMenu
					label={`Options for ${track.title || "track"}`}
					title={track.title || "Untitled track"}
					disabled={!track.id}
					header={
						<div className="flex items-center gap-3 border-b px-5 py-4">
							<AlbumArt
								url={track.display_cover_url}
								className="size-12 rounded-lg"
							/>
							<div className="min-w-0">
								<DrawerTitle className="truncate text-left">
									{track.title || "Untitled track"}
								</DrawerTitle>
								<p className="truncate text-sm text-muted-foreground">
									{track.artist || "Unknown artist"}
								</p>
							</div>
						</div>
					}
					actions={[
						{
							label: "Note",
							icon: FileText,
							onSelect: () => setNoteOpen(true),
						},
						{
							label: "Add to playlist",
							icon: ListPlus,
							onSelect: () => onAddToPlaylist(track),
						},
						{
							label: "Edit details",
							icon: Pencil,
							onSelect: () => onEdit(track),
						},
						{
							label: "Delete from library",
							icon: Trash2,
							onSelect: () => onDelete(track),
							destructive: true,
						},
					]}
				/>
			</TrackRow>
			{noteOpen && track.id && (
				<TrackNoteDialog id={track.id} onClose={() => setNoteOpen(false)} />
			)}
		</>
	);
}
