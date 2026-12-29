import { Link } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { Button } from "#/components/ui/button";
import { cn } from "#/lib/utils";

export function AppBarButton(props: ComponentProps<typeof Button>) {
	return <Button variant="ghost" size="icon" {...props} />;
}

export function AppBarBackButton({ to }: { to: string }) {
	return (
		<AppBarButton
			nativeButton={false}
			render={<Link to={to} />}
			aria-label="Go back"
		>
			<ArrowLeft />
		</AppBarButton>
	);
}

export function AppBar({
	title,
	titleSlot,
	left,
	right,
	persistent = false,
	centerTitle = false,
	className,
}: {
	title?: string;
	titleSlot?: ReactNode;
	left?: ReactNode;
	right?: ReactNode;
	persistent?: boolean;
	centerTitle?: boolean;
	className?: string;
}) {
	return (
		<header
			className={cn(
				"z-30 bg-background pt-[env(safe-area-inset-top,0px)]",
				persistent ? "sticky top-0" : "md:hidden",
				className,
			)}
		>
			<div className="relative mx-auto flex h-16 w-full max-w-6xl items-center gap-2 px-4 md:px-5">
				{left}
				{(titleSlot ?? title) && (
					<h1
						className={cn(
							"min-w-0 flex-1 truncate text-lg font-semibold",
							centerTitle &&
								"pointer-events-none absolute left-1/2 w-max max-w-[calc(100%-8rem)] -translate-x-1/2 text-center",
						)}
					>
						{titleSlot ?? title}
					</h1>
				)}
				{right && (
					<div className="ml-auto flex shrink-0 items-center gap-1">
						{right}
					</div>
				)}
			</div>
		</header>
	);
}
