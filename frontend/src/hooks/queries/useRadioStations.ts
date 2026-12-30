import {
	type QueryClient,
	useMutation,
	useQuery,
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

export function useRadioStations() {
	return useQuery({
		queryKey: radioStationKeys.lists(),
		queryFn: listRadioStations,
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
	client.setQueryData<RadioStation[]>(
		radioStationKeys.lists(),
		(stations) => stations && update(stations),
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
