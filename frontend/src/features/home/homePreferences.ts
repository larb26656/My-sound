export const homeSections = [
	{ id: "recent", label: "Recent Tracks" },
	{ id: "radio", label: "Radio" },
	{ id: "playlists", label: "Your Playlists" },
	{ id: "collections", label: "Your Collections" },
] as const;

export type SectionId = (typeof homeSections)[number]["id"];
export type HomePreference = { id: SectionId; visible: boolean };
export const preferenceKey = "my-sound.home.sections";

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
	return [
		...result,
		...defaults.filter(({ id }) => !result.some((item) => item.id === id)),
	];
}

export function loadHomePreferences(): HomePreference[] {
	try {
		return normalizeHomePreferences(
			JSON.parse(localStorage.getItem(preferenceKey) ?? "null"),
		);
	} catch {
		return normalizeHomePreferences(null);
	}
}
