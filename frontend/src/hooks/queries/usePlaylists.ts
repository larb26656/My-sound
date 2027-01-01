import {
	useInfiniteQuery,
	useMutation,
	useQueryClient,
} from "@tanstack/react-query";
import type {
	CreatePlaylistInput,
	EditPlaylistInput,
} from "#/lib/api/playlists";
import {
	addTrackToPlaylist,
	createPlaylist,
	editPlaylist,
	getPlaylist,
	listPlaylists,
} from "#/lib/api/playlists";
import { playlistKeys } from "#/lib/query-keys";

export function usePlaylists(pageSize?: number) {
	return useInfiniteQuery({
		queryKey: playlistKeys.list(pageSize),
		queryFn: ({ pageParam }) => listPlaylists({ pageSize, cursor: pageParam }),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (page) => page.nextCursor || undefined,
	});
}

export function usePlaylist(id: string, pageSize?: number) {
	return useInfiniteQuery({
		queryKey: playlistKeys.detailPage(id, pageSize),
		queryFn: ({ pageParam }) =>
			getPlaylist(id, { pageSize, cursor: pageParam }),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (page) => page.nextCursor || undefined,
		enabled: !!id,
	});
}

export function useCreatePlaylist() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: (values: CreatePlaylistInput) => createPlaylist(values),
		onSuccess: () =>
			client.invalidateQueries({ queryKey: playlistKeys.lists() }),
	});
}

export function useAddTracksToPlaylist(playlistId: string) {
	const client = useQueryClient();
	return useMutation({
		mutationFn: async (trackIds: string[]) => {
			const added = [];
			for (const trackId of trackIds) {
				added.push(await addTrackToPlaylist(playlistId, trackId));
			}
			return added;
		},
		onSettled: async () => {
			await Promise.all([
				client.invalidateQueries({ queryKey: playlistKeys.detail(playlistId) }),
				client.invalidateQueries({ queryKey: playlistKeys.lists() }),
			]);
		},
	});
}

export function useAddTrackToPlaylist() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: ({
			playlistId,
			trackId,
		}: {
			playlistId: string;
			trackId: string;
		}) => addTrackToPlaylist(playlistId, trackId),
		onSettled: async (_data, _error, { playlistId }) => {
			await Promise.all([
				client.invalidateQueries({ queryKey: playlistKeys.detail(playlistId) }),
				client.invalidateQueries({ queryKey: playlistKeys.lists() }),
			]);
		},
	});
}

export function useEditPlaylist(id: string) {
	const client = useQueryClient();
	return useMutation({
		mutationFn: (values: EditPlaylistInput) => editPlaylist(id, values),
		onSuccess: () => client.invalidateQueries({ queryKey: playlistKeys.all }),
	});
}
