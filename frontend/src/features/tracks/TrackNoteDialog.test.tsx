// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, test, vi } from "vitest";
import { TrackNoteDialog } from "./TrackNoteDialog";

vi.mock("#/components/MarkdownEditor", () => ({
	MarkdownEditor: ({
		value,
		onChange,
	}: {
		value: string;
		onChange: (v: string) => void;
	}) => (
		<textarea
			aria-label="Editor"
			value={value}
			onChange={(e) => onChange(e.target.value)}
		/>
	),
}));
let stored = "# Existing note";
const server = setupServer(
	http.get("*/api/v1/tracks/:id/note", () =>
		HttpResponse.json({ success: true, data: { content: stored } }),
	),
	http.put("*/api/v1/tracks/:id/note", async ({ request }) => {
		stored = ((await request.json()) as { content: string }).content;
		return HttpResponse.json({ success: true, data: { content: stored } });
	}),
);
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
	cleanup();
	server.resetHandlers();
	stored = "# Existing note";
});
afterAll(() => server.close());
function show(onClose = vi.fn()) {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	render(
		<QueryClientProvider client={client}>
			<TrackNoteDialog id="1" onClose={onClose} />
		</QueryClientProvider>,
	);
	return onClose;
}
test("previews a draft and saves it", async () => {
	const close = show();
	const user = userEvent.setup();
	await screen.findByText("Existing note");
	await user.click(screen.getByRole("button", { name: "Edit" }));
	await user.clear(screen.getByLabelText("Editor"));
	await user.type(screen.getByLabelText("Editor"), "New draft");
	await user.click(screen.getByRole("button", { name: "View" }));
	expect(screen.getByText("New draft")).toBeTruthy();
	expect(stored).toBe("# Existing note");
	await user.click(screen.getByRole("button", { name: "Save" }));
	await vi.waitFor(() => expect(close).toHaveBeenCalled());
	expect(stored).toBe("New draft");
});
test("cancel leaves saved content unchanged", async () => {
	const close = show();
	const user = userEvent.setup();
	await screen.findByText("Existing note");
	await user.click(screen.getByRole("button", { name: "Edit" }));
	await user.clear(screen.getByLabelText("Editor"));
	await user.click(screen.getByRole("button", { name: "Cancel" }));
	expect(close).toHaveBeenCalled();
	expect(stored).toBe("# Existing note");
});

test("shows an empty note and a load failure", async () => {
	stored = "";
	const close = show();
	await screen.findByText("No note yet.");
	cleanup();
	server.use(
		http.get("*/api/v1/tracks/:id/note", () =>
			HttpResponse.json(
				{ success: false, error: { message: "Unavailable" } },
				{ status: 500 },
			),
		),
	);
	show(close);
	expect((await screen.findByRole("alert")).textContent).toContain(
		"Could not load note",
	);
});
