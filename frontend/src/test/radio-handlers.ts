import { HttpResponse, http } from "msw";
import type { CreateRadioStationInput, RadioStation } from "#/lib/api/radio";

export function radioHandlers(initial: RadioStation[] = []) {
	let stations = [...initial];
	let nextId = 1;
	return [
		http.get("*/api/v1/radio-stations", () =>
			HttpResponse.json({
				success: true,
				data: stations,
				meta: { pageSize: 10 },
			}),
		),
		http.post("*/api/v1/radio-stations", async ({ request }) => {
			const input = (await request.json()) as CreateRadioStationInput;
			const station = {
				...input,
				id: `station-${nextId++}`,
				created_at: "2026-01-01T00:00:00Z",
			};
			stations = [station, ...stations];
			return HttpResponse.json(
				{ success: true, data: station },
				{ status: 201 },
			);
		}),
		http.put("*/api/v1/radio-stations/:id", async ({ params, request }) => {
			const input = (await request.json()) as CreateRadioStationInput;
			const station = stations.find((item) => item.id === params.id);
			if (!station)
				return HttpResponse.json(
					{
						success: false,
						error: { code: "NOT_FOUND", message: "Not found" },
					},
					{ status: 404 },
				);
			Object.assign(station, input);
			return HttpResponse.json({ success: true, data: station });
		}),
		http.delete("*/api/v1/radio-stations/:id", ({ params }) => {
			stations = stations.filter((item) => item.id !== params.id);
			return new HttpResponse(null, { status: 204 });
		}),
	];
}
