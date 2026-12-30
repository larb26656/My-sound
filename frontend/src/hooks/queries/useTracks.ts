import {
	useInfiniteQuery,
	useMutation,
	useQuery,
	useQueryClient,
} from "@tanstack/react-query";
import type { CreateTrackInput, EditTrackInput, Track } from "#/lib/api/tracks";
import {
	confirmTrackUpload,
	createTrack,
	deleteTrack,
	editTrack,
	getTrack,
	getTrackAudio,
	listTracks,
	putTrackAudio,
	startTrackUpload,
} from "#/lib/api/tracks";
import { collectionKeys, playlistKeys, trackKeys } from "#/lib/query-keys";

export function useTracks(pageSize?: number) {
	return useInfiniteQuery({
		queryKey: trackKeys.list(pageSize),
		queryFn: ({ pageParam }) => listTracks({ pageSize, cursor: pageParam }),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (page) => page.nextCursor || undefined,
	});
}
export function useTrack(id: string) {
	return useQuery({
		queryKey: trackKeys.detail(id),
		queryFn: () => getTrack(id),
		enabled: !!id,
	});
}
/** The live version of a Track held elsewhere, such as in the player. */
export function useLiveTrack(snapshot: Track | null) {
	const id = snapshot?.id ?? "";
	const { data } = useQuery({
		queryKey: trackKeys.detail(id),
		queryFn: () => getTrack(id),
		enabled: !!id,
		// Drop unused data so an earlier visit never overrides a newer snapshot.
		gcTime: 0,
	});
	return data ?? snapshot;
}
export function useCreateTrack() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: (values: CreateTrackInput) => createTrack(values),
		onSuccess: () => client.invalidateQueries({ queryKey: trackKeys.lists() }),
	});
}
export function useEditTrack() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: ({ id, values }: { id: string; values: EditTrackInput }) =>
			editTrack(id, values),
		onSuccess: async (_track, { id }) => {
			await Promise.all([
				client.invalidateQueries({ queryKey: trackKeys.lists() }),
				client.invalidateQueries({ queryKey: trackKeys.detail(id) }),
				client.invalidateQueries({ queryKey: collectionKeys.all }),
			]);
		},
	});
}
export function useDeleteTrack() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: deleteTrack,
		onSuccess: async () => {
			await Promise.all([
				client.invalidateQueries({ queryKey: trackKeys.lists() }),
				client.invalidateQueries({ queryKey: playlistKeys.all }),
				client.invalidateQueries({ queryKey: collectionKeys.all }),
			]);
		},
	});
}
export function useStartTrackUpload() {
	return useMutation({
		mutationFn: ({ id, filename }: { id: string; filename: string }) =>
			startTrackUpload(id, filename),
	});
}
export function usePutTrackAudio() {
	return useMutation({
		mutationFn: ({ url, file }: { url: string; file: File }) =>
			putTrackAudio(url, file),
	});
}
export function useConfirmTrackUpload() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: ({ id, fileId }: { id: string; fileId: string }) =>
			confirmTrackUpload(id, fileId),
		onSuccess: async (_track, { id }) => {
			await Promise.all([
				client.invalidateQueries({ queryKey: trackKeys.lists() }),
				client.invalidateQueries({ queryKey: trackKeys.detail(id) }),
				client.invalidateQueries({ queryKey: collectionKeys.all }),
			]);
		},
	});
}
export function useTrackAudio() {
	return useMutation({ mutationFn: getTrackAudio });
}
