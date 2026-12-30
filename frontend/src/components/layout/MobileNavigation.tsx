import { Link, useLocation } from "@tanstack/react-router";
import { House, Library, ListMusic, Music2, Radio } from "lucide-react";
import { cn } from "#/lib/utils";

const destinations = [
	{ to: "/", label: "Home", Icon: House },
	{ to: "/tracks", label: "Tracks", Icon: Music2 },
	{ to: "/playlists", label: "Playlists", Icon: ListMusic },
	{ to: "/radio", label: "Radio", Icon: Radio },
	{ to: "/collections", label: "Collections", Icon: Library },
] as const;

export function MobileNavigation() {
	const pathname = useLocation({ select: (location) => location.pathname });
	// Show navigation again when the destination changes.
	return <FloatingNavigation key={pathname} pathname={pathname} />;
}

function FloatingNavigation({ pathname }: { pathname: string }) {
	return (
		<div className="pointer-events-none fixed inset-x-0 bottom-0 z-20 md:hidden">
			<nav
				aria-label="Main navigation"
				className={cn(
					"pointer-events-auto flex w-full items-stretch justify-around border-t border-border/60 bg-background px-2 pt-1 pb-[env(safe-area-inset-bottom,0px)]",
				)}
			>
				{destinations.map(({ to, label, Icon }) => {
					const active =
						to === "/"
							? pathname === "/"
							: pathname === to || pathname.startsWith(`${to}/`);
					return (
						<Link
							key={to}
							to={to}
							activeOptions={{ exact: to === "/" }}
							aria-label={label}
							onClick={(event) => {
								if (
									to === "/" &&
									active &&
									event.button === 0 &&
									!event.metaKey &&
									!event.ctrlKey &&
									!event.shiftKey &&
									!event.altKey
								) {
									event.preventDefault();
									window.scrollTo({ top: 0, behavior: "smooth" });
								}
							}}
							aria-current={active ? "page" : undefined}
							className={cn(
								"flex min-h-12 min-w-14 flex-1 flex-col items-center justify-center gap-0.5 rounded-lg px-2 py-1 text-[11px] font-medium outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background",
								active ? "text-primary" : "text-muted-foreground",
							)}
						>
							<Icon className="size-[18px] shrink-0" aria-hidden="true" />
							<span>{label}</span>
						</Link>
					);
				})}
			</nav>
		</div>
	);
}
