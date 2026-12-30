import { createFileRoute, Outlet } from "@tanstack/react-router";
import { MobileNavigation } from "#/components/layout/MobileNavigation";
import { usePlayerStore } from "#/stores/player";

// Dock for mobile navigation.
// The desktop sidebar and the <main> column live on `_shell`. This route is pathless.
export const Route = createFileRoute("/_app/_shell/_main")({
	component: DockLayout,
});

function DockLayout() {
	const hasPlayer = usePlayerStore(
		(state) => !!(state.track || state.radioStation),
	);
	return (
		<>
			<div
				className={
					hasPlayer
						? "pb-[calc(13rem+env(safe-area-inset-bottom,0px))] md:pb-28"
						: "pb-[calc(3.25rem+env(safe-area-inset-bottom,0px))] md:pb-0"
				}
			>
				<Outlet />
			</div>
			<MobileNavigation />
		</>
	);
}
