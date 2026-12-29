import { ListPlus, MoreHorizontal, Pencil, Play, Trash2 } from "lucide-react";
import { useState } from "react";
import { AlbumArt } from "#/components/AlbumArt";
import { Button } from "#/components/ui/button";
import {
	Drawer,
	DrawerContent,
	DrawerTitle,
	DrawerTrigger,
} from "#/components/ui/drawer";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import type { Track } from "#/lib/api/tracks";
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
	const [optionsOpen, setOptionsOpen] = useState(false);
	const chooseOption = (action: (track: Track) => void) => {
		action(track);
		setOptionsOpen(false);
	};

	return (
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
			<div className="hidden md:block">
				<DropdownMenu>
					<DropdownMenuTrigger
						render={
							<Button
								variant="ghost"
								size="icon"
								aria-label={`Options for ${track.title || "track"}`}
								disabled={!track.id}
							/>
						}
					>
						<MoreHorizontal className="size-4" />
					</DropdownMenuTrigger>
					<DropdownMenuContent align="end">
						<DropdownMenuItem onClick={() => onEdit(track)}>
							<Pencil />
							Edit details
						</DropdownMenuItem>
						<DropdownMenuItem
							variant="destructive"
							onClick={() => onDelete(track)}
						>
							<Trash2 />
							Delete from library
						</DropdownMenuItem>
					</DropdownMenuContent>
				</DropdownMenu>
			</div>
			<Drawer open={optionsOpen} onOpenChange={setOptionsOpen}>
				<DrawerTrigger
					render={
						<Button
							className="md:hidden"
							variant="ghost"
							size="icon"
							aria-label={`Options for ${track.title || "track"}`}
							disabled={!track.id}
						/>
					}
				>
					<MoreHorizontal className="size-4" />
				</DrawerTrigger>
				<DrawerContent className="rounded-t-3xl pb-[env(safe-area-inset-bottom)]">
					<div className="mx-auto mt-3 h-1 w-12 rounded-full bg-muted-foreground/40" />
					<div className="flex items-center gap-3 border-b px-5 py-4">
						<AlbumArt url={track.cover_url} className="size-12 rounded-lg" />
						<div className="min-w-0">
							<DrawerTitle className="truncate text-left">
								{track.title || "Untitled track"}
							</DrawerTitle>
							<p className="truncate text-sm text-muted-foreground">
								{track.artist || "Unknown artist"}
							</p>
						</div>
					</div>
					<div className="grid gap-1 p-3">
						<Button
							variant="ghost"
							className="h-12 justify-start gap-3 px-3 text-base"
							onClick={() => chooseOption(onEdit)}
						>
							<Pencil className="size-5" />
							Edit details
						</Button>
						<Button
							variant="ghost"
							className="h-12 justify-start gap-3 px-3 text-base"
							onClick={() => chooseOption(onAddToPlaylist)}
						>
							<ListPlus className="size-5" />
							Add to playlist
						</Button>
						<Button
							variant="ghost"
							className="h-12 justify-start gap-3 px-3 text-base text-destructive hover:text-destructive"
							onClick={() => chooseOption(onDelete)}
						>
							<Trash2 className="size-5" />
							Delete from library
						</Button>
					</div>
				</DrawerContent>
			</Drawer>
			<Button
				variant="ghost"
				size="icon"
				aria-label={`Add ${track.title || "track"} to playlist`}
				disabled={!track.id}
				onClick={() => onAddToPlaylist(track)}
			>
				<ListPlus className="size-4" />
			</Button>
		</TrackRow>
	);
}
