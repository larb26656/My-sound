import { Image, ListPlus, MoreHorizontal, Pencil } from "lucide-react";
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

export function PlaylistActions({
	onEdit,
	onEditCover,
	onAddTracks,
}: {
	onEdit: () => void;
	onEditCover: () => void;
	onAddTracks: () => void;
}) {
	const [open, setOpen] = useState(false);
	const actions = [
		{ label: "Edit playlist", Icon: Pencil, action: onEdit },
		{ label: "Edit cover", Icon: Image, action: onEditCover },
		{ label: "Add tracks", Icon: ListPlus, action: onAddTracks },
	];
	return (
		<>
			<div className="hidden md:block">
				<DropdownMenu>
					<DropdownMenuTrigger
						render={
							<Button
								variant="ghost"
								size="icon"
								aria-label="Playlist options"
							/>
						}
					>
						<MoreHorizontal />
					</DropdownMenuTrigger>
					<DropdownMenuContent align="end">
						{actions.map(({ label, Icon, action }) => (
							<DropdownMenuItem key={label} onClick={action}>
								<Icon />
								{label}
							</DropdownMenuItem>
						))}
					</DropdownMenuContent>
				</DropdownMenu>
			</div>
			<Drawer open={open} onOpenChange={setOpen}>
				<DrawerTrigger
					render={
						<Button
							className="md:hidden"
							variant="ghost"
							size="icon"
							aria-label="Playlist options"
						/>
					}
				>
					<MoreHorizontal />
				</DrawerTrigger>
				<DrawerContent className="rounded-t-3xl pb-[env(safe-area-inset-bottom)]">
					<div className="mx-auto mt-3 h-1 w-12 rounded-full bg-muted-foreground/40" />
					<DrawerTitle className="px-5 pt-4">Playlist options</DrawerTitle>
					<div className="grid gap-1 p-3">
						{actions.map(({ label, Icon, action }) => (
							<Button
								key={label}
								variant="ghost"
								className="h-12 justify-start gap-3 px-3 text-base"
								onClick={() => {
									setOpen(false);
									action();
								}}
							>
								<Icon className="size-5" />
								{label}
							</Button>
						))}
					</div>
				</DrawerContent>
			</Drawer>
		</>
	);
}
