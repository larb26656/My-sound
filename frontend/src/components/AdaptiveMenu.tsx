import { type LucideIcon, MoreHorizontal } from "lucide-react";
import { type ReactNode, useState } from "react";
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

export type AdaptiveMenuAction = {
	label: string;
	icon: LucideIcon;
	onSelect: () => void;
	destructive?: boolean;
};

export function AdaptiveMenu({
	label,
	title,
	header,
	actions,
	disabled,
	dropdownOnly = false,
}: {
	label: string;
	title: string;
	header?: ReactNode;
	actions: AdaptiveMenuAction[];
	disabled?: boolean;
	dropdownOnly?: boolean;
}) {
	const [open, setOpen] = useState(false);
	return (
		<>
			<div className={dropdownOnly ? undefined : "hidden md:block"}>
				<DropdownMenu>
					<DropdownMenuTrigger
						render={
							<Button
								variant="ghost"
								size="icon"
								aria-label={label}
								disabled={disabled}
							/>
						}
					>
						<MoreHorizontal className="size-4" />
					</DropdownMenuTrigger>
					<DropdownMenuContent align="end">
						{actions.map(
							({ label: actionLabel, icon: Icon, onSelect, destructive }) => (
								<DropdownMenuItem
									key={actionLabel}
									variant={destructive ? "destructive" : "default"}
									onClick={onSelect}
								>
									<Icon />
									{actionLabel}
								</DropdownMenuItem>
							),
						)}
					</DropdownMenuContent>
				</DropdownMenu>
			</div>
			{!dropdownOnly && (
				<Drawer open={open} onOpenChange={setOpen}>
					<DrawerTrigger
						render={
							<Button
								className="md:hidden"
								variant="ghost"
								size="icon"
								aria-label={label}
								disabled={disabled}
							/>
						}
					>
						<MoreHorizontal className="size-4" />
					</DrawerTrigger>
					<DrawerContent className="rounded-t-3xl pb-[env(safe-area-inset-bottom)]">
						<div className="mx-auto mt-3 h-1 w-12 rounded-full bg-muted-foreground/40" />
						{header ?? <DrawerTitle className="px-5 pt-4">{title}</DrawerTitle>}
						<div className="grid gap-1 p-3">
							{actions.map(
								({ label: actionLabel, icon: Icon, onSelect, destructive }) => (
									<Button
										key={actionLabel}
										variant="ghost"
										className={`h-12 justify-start gap-3 px-3 text-base ${destructive ? "text-destructive hover:text-destructive" : ""}`}
										onClick={() => {
											setOpen(false);
											onSelect();
										}}
									>
										<Icon className="size-5" />
										{actionLabel}
									</Button>
								),
							)}
						</div>
					</DrawerContent>
				</Drawer>
			)}
		</>
	);
}
