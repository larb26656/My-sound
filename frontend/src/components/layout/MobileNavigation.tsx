import { Link, useLocation } from "@tanstack/react-router";
import { House, Library, Radio } from "lucide-react";
import { BottomNavigation } from "#/components/BottomNavigation";

const destinations = [
	{ to: "/", label: "Home", Icon: House },
	{ to: "/library", label: "Library", Icon: Library },
	{ to: "/radio", label: "Radio", Icon: Radio },
] as const;

export function MobileNavigation() {
	const pathname = useLocation({ select: (location) => location.pathname });
	return (
		<BottomNavigation key={pathname} aria-label="Main navigation">
			{destinations.map(({ to, label, Icon }) => {
				const active =
					to === "/"
						? pathname === "/"
						: pathname === to || pathname.startsWith(`${to}/`);
				return (
					<BottomNavigation.Item
						key={to}
						active={active}
						render={
							<Link
								to={to}
								activeOptions={{ exact: to === "/" }}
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
							/>
						}
					>
						<Icon className="size-[18px] shrink-0" aria-hidden="true" />
						<span>{label}</span>
					</BottomNavigation.Item>
				);
			})}
		</BottomNavigation>
	);
}
