import { GripVertical, SlidersHorizontal } from "lucide-react";
import { useRef } from "react";
import { AppBarButton } from "#/components/layout/AppBar";
import { Button } from "#/components/ui/button";
import {
	Drawer,
	DrawerClose,
	DrawerContent,
	DrawerDescription,
	DrawerTitle,
	DrawerTrigger,
} from "#/components/ui/drawer";
import {
	type HomePreference,
	homeSections,
	type SectionId,
} from "./homePreferences";

export function CustomizeHome({
	preferences,
	onChange,
}: {
	preferences: HomePreference[];
	onChange: (preferences: HomePreference[]) => void;
}) {
	const dragging = useRef<SectionId | null>(null);
	const move = (id: SectionId, target: SectionId) => {
		const from = preferences.findIndex((item) => item.id === id);
		const to = preferences.findIndex((item) => item.id === target);
		if (from < 0 || to < 0 || from === to) return;
		const next = [...preferences];
		const [item] = next.splice(from, 1);
		next.splice(to, 0, item);
		onChange(next);
	};
	return (
		<Drawer>
			<DrawerTrigger render={<AppBarButton aria-label="Customize Home" />}>
				<SlidersHorizontal />
			</DrawerTrigger>
			<DrawerContent className="mx-auto w-full max-w-xl bg-[#1c1c1e] text-white [--drawer-bleed-background:#1c1c1e]">
				<div className="overflow-y-auto px-5 pt-5 pb-[max(1.25rem,env(safe-area-inset-bottom))]">
					<div
						className="mx-auto mb-5 h-1 w-10 rounded-full bg-white/30"
						aria-hidden="true"
					/>
					<DrawerTitle className="text-xl font-semibold text-white">
						Customize Home
					</DrawerTitle>
					<DrawerDescription className="mt-2 text-white/60">
						Choose what to show and drag to reorder your sections.
					</DrawerDescription>
					<div className="mt-5 divide-y divide-white/10">
						{preferences.map((item, index) => {
							const label =
								homeSections.find((section) => section.id === item.id)?.label ??
								item.id;
							return (
								<div
									key={item.id}
									data-section-id={item.id}
									className="flex min-h-16 items-center gap-3"
								>
									<button
										type="button"
										aria-label={`Reorder ${label}`}
										aria-describedby="reorder-help"
										className="touch-none cursor-grab rounded p-2 text-white/50 focus-visible:outline-2 focus-visible:outline-white active:cursor-grabbing"
										onPointerDown={(event) => {
											dragging.current = item.id;
											event.currentTarget.setPointerCapture(event.pointerId);
										}}
										onPointerMove={(event) => {
											if (!dragging.current) return;
											const element = document
												.elementFromPoint(event.clientX, event.clientY)
												?.closest<HTMLElement>("[data-section-id]");
											const target = preferences.find(
												(entry) => entry.id === element?.dataset.sectionId,
											);
											if (target) move(dragging.current, target.id);
										}}
										onPointerUp={() => {
											dragging.current = null;
										}}
										onPointerCancel={() => {
											dragging.current = null;
										}}
										onKeyDown={(event) => {
											const target =
												preferences[
													index +
														(event.key === "ArrowUp"
															? -1
															: event.key === "ArrowDown"
																? 1
																: 0)
												];
											if (target && target.id !== item.id) {
												event.preventDefault();
												move(item.id, target.id);
											}
										}}
									>
										<GripVertical size={20} />
									</button>
									<span className="flex-1 font-medium">{label}</span>
									<button
										type="button"
										role="switch"
										aria-label={`Show ${label}`}
										aria-checked={item.visible}
										onClick={() =>
											onChange(
												preferences.map((entry) =>
													entry.id === item.id
														? { ...entry, visible: !entry.visible }
														: entry,
												),
											)
										}
										className={`relative h-7 w-12 rounded-full transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white ${item.visible ? "bg-green-500" : "bg-white/25"}`}
									>
										<span
											className={`absolute top-1 size-5 rounded-full bg-white transition-transform ${item.visible ? "left-1 translate-x-5" : "left-1"}`}
										/>
									</button>
								</div>
							);
						})}
					</div>
					<p id="reorder-help" className="sr-only">
						Use the up and down arrow keys to reorder.
					</p>
					<DrawerClose render={<Button className="mt-6 w-full" />}>
						Done
					</DrawerClose>
				</div>
			</DrawerContent>
		</Drawer>
	);
}
