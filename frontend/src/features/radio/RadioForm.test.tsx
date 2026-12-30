// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, test } from "vitest";
import { radioHandlers } from "#/test/radio-handlers";
import { CreateRadioStationDialog } from "./CreateRadioStationDialog";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
	cleanup();
	server.resetHandlers();
});
afterAll(() => server.close());
function renderForm() {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<CreateRadioStationDialog open onOpenChange={() => {}} />
		</QueryClientProvider>,
	);
}
test("requires a name and a valid stream URL", async () => {
	renderForm();
	const user = userEvent.setup();
	await user.click(screen.getByRole("button", { name: "Add station" }));
	expect(await screen.findByText("Please enter a station name")).toBeTruthy();
	expect(screen.getByText("Please enter a stream URL")).toBeTruthy();
	await user.type(screen.getByLabelText("Name"), "Jazz");
	await user.type(screen.getByLabelText("Stream URL"), "ftp://example.com");
	await user.click(screen.getByRole("button", { name: "Add station" }));
	expect(
		await screen.findByText("Enter a valid HTTP or HTTPS URL"),
	).toBeTruthy();
});
test("shows a failed save and retries with the entered values", async () => {
	let calls = 0;
	server.use(
		http.post("*/api/v1/radio-stations", async () => {
			calls++;
			if (calls === 1)
				return HttpResponse.json(
					{
						success: false,
						error: { code: "INTERNAL_SERVER_ERROR", message: "Save failed" },
					},
					{ status: 500 },
				);
			return HttpResponse.json(
				{
					success: true,
					data: {
						id: "1",
						name: "Jazz",
						stream_url: "https://example.com/live",
						created_at: "2026-01-01T00:00:00Z",
					},
				},
				{ status: 201 },
			);
		}),
		...radioHandlers(),
	);
	renderForm();
	const user = userEvent.setup();
	await user.type(screen.getByLabelText("Name"), "Jazz");
	await user.type(
		screen.getByLabelText("Stream URL"),
		"https://example.com/live",
	);
	await user.click(screen.getByRole("button", { name: "Add station" }));
	await screen.findByRole("alert");
	expect(screen.getByRole("alert").textContent).toContain("Save failed");
	await user.click(screen.getByRole("button", { name: "Add station" }));
	await waitFor(() => expect(calls).toBe(2));
});
