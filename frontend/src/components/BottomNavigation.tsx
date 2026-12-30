import { useRender } from "@base-ui/react/use-render";
import type { ComponentProps } from "react";
import { cn } from "#/lib/utils";

function BottomNavigation({ className, ...props }: ComponentProps<"nav">) {
	return (
		<div className="pointer-events-none fixed inset-x-0 bottom-0 z-20 md:hidden">
			<nav
				className={cn(
					"pointer-events-auto flex w-full items-stretch justify-around border-t border-border/60 bg-background px-2 pt-1 pb-[env(safe-area-inset-bottom,0px)]",
					className,
				)}
				{...props}
			/>
		</div>
	);
}
function BottomNavigationItem({
	active = false,
	className,
	render,
	...props
}: useRender.ComponentProps<"button"> & { active?: boolean }) {
	return useRender({
		defaultTagName: "button",
		render,
		props: {
			...props,
			className: cn(
				"flex min-h-12 min-w-14 flex-1 flex-col items-center justify-center gap-0.5 rounded-lg px-2 py-1 text-[11px] font-medium outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background",
				active ? "text-primary" : "text-muted-foreground",
				className,
			),
		},
	});
}
BottomNavigation.Item = BottomNavigationItem;
export { BottomNavigation };
