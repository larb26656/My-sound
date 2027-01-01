import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { deleteTrackProgress, getLatestPlayback } from "#/lib/api/playback";
import { playbackKeys } from "#/lib/query-keys";

export function useLatestPlayback() {
	return useQuery({
		queryKey: playbackKeys.latest(),
		queryFn: getLatestPlayback,
	});
}

export function useDiscardPlayback() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: deleteTrackProgress,
		onSuccess: () =>
			client.invalidateQueries({ queryKey: playbackKeys.latest() }),
	});
}
