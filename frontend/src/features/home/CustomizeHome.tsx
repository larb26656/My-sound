import {
	closestCenter,
	DndContext,
	PointerSensor,
	useSensor,
	useSensors,
} from "@dnd-kit/core";
import {
	arrayMove,
	SortableContext,
	useSortable,
	verticalListSortingStrategy,
} from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import { GripVertical, SlidersHorizontal } from "lucide-react";
import { useState } from "react";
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
import { type HomePreference, homeSections } from "./homePreferences";

function SortableSection({
	item,
	onToggle,
	onMove,
}: {
	item: HomePreference;
	onToggle: () => void;
	onMove: (direction: number) => void;
}) {
	const {
		attributes,
		listeners,
		setNodeRef,
		setActivatorNodeRef,
		transform,
		transition,
		isDragging,
	} = useSortable({ id: item.id });
	const label =
		homeSections.find((section) => section.id === item.id)?.label ?? item.id;
	return (
		<div
			ref={setNodeRef}
			data-section-id={item.id}
			style={{
				transform: CSS.Transform.toString(transform),
				transition,
				opacity: isDragging ? 0.6 : 1,
			}}
			className="flex min-h-16 items-center gap-3"
		>
			<button
				ref={setActivatorNodeRef}
				data-base-ui-swipe-ignore
				type="button"
				{...attributes}
				{...listeners}
				aria-label={`Reorder ${label}`}
				onKeyDown={(event) => {
					if (event.key === "ArrowUp" || event.key === "ArrowDown") {
						event.preventDefault();
						onMove(event.key === "ArrowUp" ? -1 : 1);
					}
				}}
				className="touch-none cursor-grab rounded p-2 text-white/50 focus-visible:outline-2 focus-visible:outline-white active:cursor-grabbing"
			>
				<GripVertical size={20} />
			</button>
			<span className="flex-1 font-medium">{label}</span>
			<button
				type="button"
				role="switch"
				aria-label={`Show ${label}`}
				aria-checked={item.visible}
				onClick={onToggle}
				className={`relative h-7 w-12 rounded-full transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white ${item.visible ? "bg-green-500" : "bg-white/25"}`}
			>
				<span
					className={`absolute top-1 size-5 rounded-full bg-white transition-transform ${item.visible ? "left-1 translate-x-5" : "left-1"}`}
				/>
			</button>
		</div>
	);
}

export function CustomizeHome({
	preferences,
	onChange,
}: {
	preferences: HomePreference[];
	onChange: (preferences: HomePreference[]) => void;
}) {
	const sensors = useSensors(useSensor(PointerSensor));
	const [announcement, setAnnouncement] = useState("");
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
					<DndContext
						sensors={sensors}
						accessibility={{
							screenReaderInstructions: {
								draggable:
									"Use the up and down arrow keys to reorder sections.",
							},
						}}
						collisionDetection={closestCenter}
						onDragEnd={({ active, over }) => {
							if (!over || active.id === over.id) return;
							const from = preferences.findIndex(
								(item) => item.id === active.id,
							);
							const to = preferences.findIndex((item) => item.id === over.id);
							if (from !== -1 && to !== -1)
								onChange(arrayMove(preferences, from, to));
						}}
					>
						<SortableContext
							items={preferences.map(({ id }) => id)}
							strategy={verticalListSortingStrategy}
						>
							<div className="mt-5 divide-y divide-white/10">
								{preferences.map((item, index) => (
									<SortableSection
										key={item.id}
										item={item}
										onMove={(direction) => {
											const target = index + direction;
											if (target < 0 || target >= preferences.length) return;
											onChange(arrayMove(preferences, index, target));
											const label = homeSections.find(
												(section) => section.id === item.id,
											)?.label;
											setAnnouncement(
												`${label} moved to position ${target + 1} of ${preferences.length}.`,
											);
										}}
										onToggle={() =>
											onChange(
												preferences.map((entry) =>
													entry.id === item.id
														? { ...entry, visible: !entry.visible }
														: entry,
												),
											)
										}
									/>
								))}
							</div>
						</SortableContext>
					</DndContext>
					<output className="sr-only">{announcement}</output>
					<DrawerClose render={<Button className="mt-6 w-full" />}>
						Done
					</DrawerClose>
				</div>
			</DrawerContent>
		</Drawer>
	);
}
