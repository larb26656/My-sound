// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { CreatePlaylistDialog } from "./CreatePlaylistDialog";

afterEach(cleanup);

test("requires a name and submits trimmed playlist details", async () => {
	const submit = vi.fn();
	render(
		<CreatePlaylistDialog
			open
			onOpenChange={() => {}}
			onSubmit={submit}
			isSubmitting={false}
		/>,
	);
	const user = userEvent.setup();
	await user.click(screen.getByRole("button", { name: "Create playlist" }));
	expect(await screen.findByText("Please enter a playlist name")).toBeTruthy();
	await user.type(screen.getByLabelText("Name"), "  Morning  ");
	await user.type(
		screen.getByLabelText("Description (optional)"),
		"  Calm sounds  ",
	);
	await user.click(screen.getByRole("button", { name: "Create playlist" }));
	expect(submit).toHaveBeenCalledWith(
		{ name: "Morning", description: "Calm sounds" },
		undefined,
	);
});

test("shows a save error and disables submission while creating", () => {
	render(
		<CreatePlaylistDialog
			open
			onOpenChange={() => {}}
			onSubmit={() => {}}
			isSubmitting
			error="Could not save"
		/>,
	);
	expect(screen.getByRole("alert").textContent).toContain("Could not save");
	expect(
		screen
			.getByRole("button", { name: "Creating..." })
			.hasAttribute("disabled"),
	).toBe(true);
});
