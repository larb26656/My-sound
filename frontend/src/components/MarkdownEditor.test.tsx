// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, expect, test } from "vitest";
import { MarkdownEditor } from "./MarkdownEditor";

afterEach(cleanup);
test("preserves a representative draft across source and rich text modes", async () => {
	const markdown =
		"# Heading\n\n[Link](https://example.com)\n\n| A | B |\n| --- | --- |\n| C | D |\n\n```js\nconst x = 1\n```";
	function Example() {
		const [value, setValue] = useState(markdown);
		return <MarkdownEditor value={value} onChange={setValue} />;
	}
	render(<Example />);
	const user = userEvent.setup();
	await user.click(screen.getByRole("button", { name: "Markdown source" }));
	expect(
		(screen.getByLabelText("Markdown source") as HTMLTextAreaElement).value,
	).toBe(markdown);
	await user.click(screen.getByRole("button", { name: "Rich text" }));
	await user.click(screen.getByRole("button", { name: "Markdown source" }));
	expect(
		(screen.getByLabelText("Markdown source") as HTMLTextAreaElement).value,
	).toBe(markdown);
});

test("preserves unsupported source when rich text cannot parse it", async () => {
	function Example() {
		const [value, setValue] = useState("");
		return <MarkdownEditor value={value} onChange={setValue} />;
	}
	render(<Example />);
	const user = userEvent.setup();
	await user.click(screen.getByRole("button", { name: "Markdown source" }));
	const source = screen.getByLabelText("Markdown source");
	await user.type(source, "<div>raw HTML</div>");
	await user.click(screen.getByRole("button", { name: "Rich text" }));
	expect(await screen.findByRole("alert")).toBeTruthy();
	expect(
		(screen.getByLabelText("Markdown source") as HTMLTextAreaElement).value,
	).toBe("<div>raw HTML</div>");
});
