import { api } from "./client";
import { cursorParams, nextCursor } from "./cursor";
import type { components, paths } from "./schema";

type Schemas = components["schemas"];
export type RadioStation =
	Schemas["internal_modules_radio_adapter_http.radioStationResponse"];
export type CreateRadioStationInput =
	Schemas["internal_modules_radio_adapter_http.createRadioStationRequest"];

export type EditRadioStationInput =
	Schemas["internal_modules_radio_adapter_http.editRadioStationRequest"];
export type RadioStationListOptions = NonNullable<
	paths["/api/v1/radio-stations"]["get"]["parameters"]["query"]
>;

const radioStationPath = (id: string) =>
	`/radio-stations/${encodeURIComponent(id)}`;

export async function listRadioStations(options: RadioStationListOptions = {}) {
	const query = cursorParams(options).toString();
	const result = await api<RadioStation[], unknown>(
		`/radio-stations${query ? `?${query}` : ""}`,
	);
	return { stations: result.data, nextCursor: nextCursor(result.meta) };
}
export async function createRadioStation(values: CreateRadioStationInput) {
	return (
		await api<RadioStation>("/radio-stations", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(values),
		})
	).data;
}
export async function editRadioStation(
	id: string,
	values: EditRadioStationInput,
) {
	return (
		await api<RadioStation>(radioStationPath(id), {
			method: "PUT",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(values),
		})
	).data;
}
export async function deleteRadioStation(id: string) {
	await api<void>(radioStationPath(id), { method: "DELETE" });
}
