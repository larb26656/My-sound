// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, test, vi } from "vitest";
import { EditCoverDialog } from "./EditCoverDialog";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
	cleanup();
	server.resetHandlers();
});
afterAll(() => server.close());

test("keeps the dialog open after cover removal fails and retries", async () => {
	let attempts = 0;
	server.use(
		http.delete("*/api/v1/playlists/playlist-1/cover", () => {
			attempts++;
			return attempts === 1
				? HttpResponse.json(
						{
							success: false,
							error: {
								code: "INTERNAL_SERVER_ERROR",
								message: "Removal failed",
							},
						},
						{ status: 500 },
					)
				: new HttpResponse(null, { status: 204 });
		}),
	);
	const close = vi.fn();
	const saved = vi.fn();
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<EditCoverDialog
				open
				onOpenChange={close}
				entity="playlists"
				id="playlist-1"
				url="/cover.webp"
				onSaved={saved}
			/>
		</QueryClientProvider>,
	);
	const user = userEvent.setup();
	await user.click(screen.getByRole("button", { name: "Remove cover" }));
	await user.click(screen.getByRole("button", { name: /^Save$/ }));
	expect((await screen.findByRole("alert")).textContent).toContain(
		"Removal failed",
	);
	expect(close).not.toHaveBeenCalled();
	await user.click(screen.getByRole("button", { name: /^Save$/ }));
	await waitFor(() => expect(saved).toHaveBeenCalledWith("removed"));
	expect(close).toHaveBeenCalledWith(false);
	expect(attempts).toBe(2);
});
