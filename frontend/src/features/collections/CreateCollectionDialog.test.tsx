// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { CreateCollectionDialog } from "./CreateCollectionDialog";

afterEach(cleanup);

test.each([
	{ type: "Album", noun: "album", error: "Please enter an album name" },
	{ type: "Show", noun: "show", error: "Please enter a show name" },
])("requires a name for a $noun", async ({ type, noun, error }) => {
	render(
		<CreateCollectionDialog
			open
			onOpenChange={() => {}}
			onSubmit={() => {}}
			isSubmitting={false}
			isRetry={false}
		/>,
	);
	const user = userEvent.setup();
	await user.click(screen.getByRole("radio", { name: type }));
	await user.click(screen.getByRole("button", { name: `Create ${noun}` }));
	expect(await screen.findByText(error)).toBeTruthy();
});

test("submits trimmed show details", async () => {
	const submit = vi.fn();
	render(
		<CreateCollectionDialog
			open
			onOpenChange={() => {}}
			onSubmit={submit}
			isSubmitting={false}
			isRetry={false}
		/>,
	);
	const user = userEvent.setup();
	await user.click(screen.getByRole("radio", { name: "Show" }));
	await user.type(screen.getByLabelText("Show name"), "  Night stories  ");
	await user.click(screen.getByRole("button", { name: "Create show" }));
	expect(submit).toHaveBeenCalledWith(
		{ type: "show", name: "Night stories", description: null },
		undefined,
	);
});

test("displays a cover retry failure while saving", () => {
	render(
		<CreateCollectionDialog
			open
			onOpenChange={() => {}}
			onSubmit={() => {}}
			isSubmitting
			isRetry
			error="Cover upload failed"
		/>,
	);
	expect(screen.getByRole("alert").textContent).toContain(
		"Cover upload failed",
	);
	expect(
		screen.getByRole("button", { name: "Saving..." }).hasAttribute("disabled"),
	).toBe(true);
});
