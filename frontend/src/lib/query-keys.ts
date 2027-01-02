export const trackKeys = {
	all: ["tracks"] as const,
	lists: () => [...trackKeys.all, "list"] as const,
	list: (pageSize?: number) => [...trackKeys.lists(), { pageSize }] as const,
	detail: (id: string) => [...trackKeys.all, "detail", id] as const,
	note: (id: string) => [...trackKeys.all, "note", id] as const,
	transcript: (id: string) => [...trackKeys.all, "transcript", id] as const,
};

export const playlistKeys = {
	all: ["playlists"] as const,
	lists: () => [...playlistKeys.all, "list"] as const,
	list: (pageSize?: number) => [...playlistKeys.lists(), { pageSize }] as const,
	details: () => [...playlistKeys.all, "detail"] as const,
	detail: (id: string) => [...playlistKeys.details(), id] as const,
	detailPage: (id: string, pageSize?: number) =>
		[...playlistKeys.detail(id), { pageSize }] as const,
};

export const radioStationKeys = {
	all: ["radio-stations"] as const,
	lists: () => [...radioStationKeys.all, "list"] as const,
	list: (pageSize?: number) =>
		[...radioStationKeys.lists(), { pageSize }] as const,
};

export const playbackKeys = {
	all: ["playback"] as const,
	latest: () => [...playbackKeys.all, "latest"] as const,
};

export const collectionKeys = {
	all: ["collections"] as const,
	lists: () => [...collectionKeys.all, "list"] as const,
	list: (pageSize?: number) =>
		[...collectionKeys.lists(), { pageSize }] as const,
	detail: (id: string) => [...collectionKeys.all, "detail", id] as const,
	detailPage: (id: string, pageSize?: number) =>
		[...collectionKeys.detail(id), { pageSize }] as const,
	sortedDetail: (id: string, sort: object, pageSize?: number) =>
		[...collectionKeys.detail(id), sort, { pageSize }] as const,
};
