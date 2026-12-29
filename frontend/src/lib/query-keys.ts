export const noteKeys = {
	all: ["notes"] as const,
	detail: (id: string) => ["notes", "detail", id] as const,
};

export const trackKeys = {
	all: ["tracks"] as const,
	lists: () => [...trackKeys.all, "list"] as const,
	list: (pageSize?: number) => [...trackKeys.lists(), { pageSize }] as const,
	detail: (id: string) => [...trackKeys.all, "detail", id] as const,
};

export const playlistKeys = {
	all: ["playlists"] as const,
	lists: () => [...playlistKeys.all, "list"] as const,
	detail: (id: string) => [...playlistKeys.all, "detail", id] as const,
};
