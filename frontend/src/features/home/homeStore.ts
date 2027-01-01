import { arrayMove } from "@dnd-kit/sortable";
import { create } from "zustand";
import { persist } from "zustand/middleware";
export const homeSections = [
	{ id: "continue", label: "Continue" },
	{ id: "recent", label: "Recent Tracks" },
	{ id: "radio", label: "Radio" },
	{ id: "playlists", label: "Your Playlists" },
	{ id: "collections", label: "Your Collections" },
] as const;

export type SectionId = (typeof homeSections)[number]["id"];
export type HomePreference = { id: SectionId; visible: boolean };

export function normalizeHomePreferences(stored: unknown): HomePreference[] {
	const defaults = homeSections.map(({ id }) => ({ id, visible: true }));
	if (!Array.isArray(stored)) return defaults;
	const result: HomePreference[] = [];
	for (const item of stored) {
		const section = defaults.find(({ id }) => id === item?.id);
		if (section && !result.some(({ id }) => id === section.id)) {
			result.push({
				id: section.id,
				visible: typeof item.visible === "boolean" ? item.visible : true,
			});
		}
	}
	const missing = defaults.filter(
		({ id }) => !result.some((item) => item.id === id),
	);
	const continueSection = missing.find(({ id }) => id === "continue");
	return [
		...(continueSection ? [continueSection] : []),
		...result,
		...missing.filter(({ id }) => id !== "continue"),
	];
}

type HomeState = {
	preferences: HomePreference[];
	toggle: (id: SectionId) => void;
	move: (id: SectionId, target: SectionId) => void;
};

export const useHomeStore = create<HomeState>()(
	persist(
		(set) => ({
			preferences: normalizeHomePreferences(null),
			toggle: (id) =>
				set(({ preferences }) => ({
					preferences: preferences.map((item) =>
						item.id === id ? { ...item, visible: !item.visible } : item,
					),
				})),
			move: (id, target) =>
				set(({ preferences }) => {
					const from = preferences.findIndex((item) => item.id === id);
					const to = preferences.findIndex((item) => item.id === target);
					return from < 0 || to < 0 || from === to
						? { preferences }
						: { preferences: arrayMove(preferences, from, to) };
				}),
		}),
		{
			name: "my-sound.home.preferences",
			partialize: ({ preferences }) => ({ preferences }),
			merge: (stored, current) => ({
				...current,
				preferences: normalizeHomePreferences(
					(stored as { preferences?: unknown } | undefined)?.preferences ??
						current.preferences,
				),
			}),
		},
	),
);
