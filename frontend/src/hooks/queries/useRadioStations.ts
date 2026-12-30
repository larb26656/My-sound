import {
	type InfiniteData,
	type QueryClient,
	useInfiniteQuery,
	useMutation,
	useQueryClient,
} from "@tanstack/react-query";
import type {
	CreateRadioStationInput,
	EditRadioStationInput,
	RadioStation,
} from "#/lib/api/radio";
import {
	createRadioStation,
	deleteRadioStation,
	editRadioStation,
	listRadioStations,
} from "#/lib/api/radio";
import { radioStationKeys } from "#/lib/query-keys";
import { usePlayerStore } from "#/stores/player";

type RadioStationPage = Awaited<ReturnType<typeof listRadioStations>>;

export function useRadioStations(pageSize?: number) {
	return useInfiniteQuery({
		queryKey: radioStationKeys.list(pageSize),
		queryFn: ({ pageParam }) =>
			listRadioStations({ pageSize, cursor: pageParam }),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (page) => page.nextCursor || undefined,
	});
}

export function useCreateRadioStation() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: (values: CreateRadioStationInput) => createRadioStation(values),
		onSuccess: () =>
			client.invalidateQueries({ queryKey: radioStationKeys.lists() }),
	});
}

/** Applies a saved change to the cached list so it holds even if the refresh fails. */
function updateCachedStations(
	client: QueryClient,
	update: (stations: RadioStation[]) => RadioStation[],
) {
	client.setQueriesData<InfiniteData<RadioStationPage>>(
		{ queryKey: radioStationKeys.lists() },
		(data) =>
			data && {
				...data,
				pages: data.pages.map((page) => ({
					...page,
					stations: update(page.stations),
				})),
			},
	);
	return client.invalidateQueries({ queryKey: radioStationKeys.lists() });
}

export function useEditRadioStation(id: string | undefined) {
	const client = useQueryClient();
	return useMutation({
		mutationFn: async (values: EditRadioStationInput) => {
			if (!id) throw new Error("No radio station selected");
			return editRadioStation(id, values);
		},
		onSuccess: (station) => {
			usePlayerStore.getState().renameRadioStation(station.id, station.name);
			return updateCachedStations(client, (stations) =>
				stations.map((item) => (item.id === station.id ? station : item)),
			);
		},
	});
}

export function useDeleteRadioStation() {
	const client = useQueryClient();
	return useMutation({
		mutationFn: deleteRadioStation,
		onSuccess: (_, id) => {
			usePlayerStore.getState().clearRadioStation(id);
			return updateCachedStations(client, (stations) =>
				stations.filter((item) => item.id !== id),
			);
		},
	});
}
