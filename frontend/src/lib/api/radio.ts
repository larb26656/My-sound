import { api } from "./client";
import type { components } from "./schema";

type Schemas = components["schemas"];
export type RadioStation =
	Schemas["internal_modules_radio_adapter_http.radioStationResponse"];
export type CreateRadioStationInput =
	Schemas["internal_modules_radio_adapter_http.createRadioStationRequest"];

export type EditRadioStationInput =
	Schemas["internal_modules_radio_adapter_http.editRadioStationRequest"];

const radioStationPath = (id: string) =>
	`/radio-stations/${encodeURIComponent(id)}`;

export async function listRadioStations() {
	return (await api<RadioStation[]>("/radio-stations")).data;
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
