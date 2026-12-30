// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, test, vi } from "vitest";
import { CreateTrackDialog } from "./CreateTrackDialog";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
	cleanup();
	server.resetHandlers();
});
afterAll(() => server.close());

function renderDialog(onOpenChange = vi.fn()) {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<CreateTrackDialog open onOpenChange={onOpenChange} />
		</QueryClientProvider>,
	);
	return onOpenChange;
}

test("requires a title, artist and audio file", async () => {
	renderDialog();
	await userEvent
		.setup()
		.click(screen.getByRole("button", { name: "Add track" }));
	expect(await screen.findByText("Please enter a title")).toBeTruthy();
	expect(screen.getByText("Please enter an artist")).toBeTruthy();
	expect(screen.getByText("Choose an audio file")).toBeTruthy();
});

test("retries a failed audio upload without creating the track twice", async () => {
	const calls: string[] = [];
	let uploads = 0;
	server.use(
		http.post("*/api/v1/tracks", async ({ request }) => {
			calls.push("create");
			expect(await request.json()).toEqual({
				title: "First Light",
				artist: "Aster",
			});
			return HttpResponse.json(
				{ success: true, data: { id: "track-1" } },
				{ status: 201 },
			);
		}),
		http.post("*/api/v1/tracks/track-1/audio/uploads", () => {
			calls.push("start");
			return HttpResponse.json({
				success: true,
				data: { upload_url: "http://localhost/upload", file_id: "file-1" },
			});
		}),
		http.put("http://localhost/upload", ({ request }) => {
			calls.push("put");
			expect(request.headers.get("authorization")).toBeNull();
			return new HttpResponse(null, { status: ++uploads === 1 ? 500 : 200 });
		}),
		http.post("*/api/v1/tracks/track-1/audio/uploads/file-1/confirm", () => {
			calls.push("confirm");
			return HttpResponse.json({ success: true, data: { id: "track-1" } });
		}),
	);
	const close = renderDialog();
	const user = userEvent.setup();
	await user.type(screen.getByLabelText("Title"), "First Light");
	await user.type(screen.getByLabelText("Artist"), "Aster");
	await user.upload(
		screen.getByLabelText("Audio file"),
		new File(["audio"], "sound.mp3", { type: "audio/mpeg" }),
	);
	await user.click(screen.getByRole("button", { name: "Add track" }));
	expect((await screen.findByRole("alert")).textContent).toContain(
		"Upload failed",
	);
	expect(calls).toEqual(["create", "start", "put"]);
	await user.click(screen.getByRole("button", { name: "Add track" }));
	await waitFor(() => expect(close).toHaveBeenCalledWith(false));
	expect(calls).toEqual(["create", "start", "put", "start", "put", "confirm"]);
});
