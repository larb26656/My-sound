import { ListPlus, MoreHorizontal, Pencil, Play, Trash2 } from "lucide-react";
import { useState } from "react";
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

const artStyles = ["wave", "glow", "dawn", "road", "cloud", "water", "moon"];

type TrackListItemProps = {
	track: Track;
	index: number;
	onPlay: (track: Track) => void;
	onEdit: (track: Track) => void;
	onDelete: (track: Track) => void;
	onAddToPlaylist: (track: Track) => void;
};

export function TrackListItem({
	track,
	index,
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
		<li className="flex min-h-[4.5rem] items-center gap-3 rounded-xl px-3 transition-colors hover:bg-muted sm:gap-4 sm:px-4">
			<div
				aria-hidden="true"
				className={`home-art home-art-${artStyles[index % artStyles.length]} size-11 shrink-0 rounded-xl`}
			>
				{track.cover_key?.startsWith("http") ? (
					<img
						src={track.cover_key}
						alt=""
						className="absolute inset-0 z-10 size-full rounded-xl object-cover"
					/>
				) : null}
			</div>
			<div className="min-w-0 flex-1">
				<p className="truncate text-sm font-semibold">
					{track.title || "Untitled track"}
				</p>
				<p className="mt-1 truncate text-sm text-muted-foreground">
					{track.artist || "Unknown artist"}
				</p>
			</div>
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
						<div
							aria-hidden="true"
							className={`home-art home-art-${artStyles[index % artStyles.length]} size-12 shrink-0 rounded-lg`}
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
		</li>
	);
}
