import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { CreateRadioStationInput } from "#/lib/api/radio";
import { createRadioStation, listRadioStations } from "#/lib/api/radio";
import { radioStationKeys } from "#/lib/query-keys";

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
