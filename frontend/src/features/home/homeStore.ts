import { arrayMove } from "@dnd-kit/sortable";
import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";
import {
	type HomePreference,
	loadHomePreferences,
	normalizeHomePreferences,
	type SectionId,
} from "./homePreferences";

type HomeState = {
	preferences: HomePreference[];
	toggle: (id: SectionId) => void;
	move: (id: SectionId, target: SectionId) => void;
};

export const useHomeStore = create<HomeState>()(
	persist(
		(set) => ({
			preferences: loadHomePreferences(),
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
			storage: createJSONStorage(() => ({
				getItem: (key) => {
					try {
						return localStorage.getItem(key);
					} catch {
						return null;
					}
				},
				setItem: (key, value) => {
					try {
						localStorage.setItem(key, value);
					} catch {
						/* Storage can be unavailable. */
					}
				},
				removeItem: (key) => {
					try {
						localStorage.removeItem(key);
					} catch {
						/* Storage can be unavailable. */
					}
				},
			})),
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
