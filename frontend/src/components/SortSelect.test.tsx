// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, expect, test, vi } from "vitest";
import { SortSelect } from "./SortSelect";

afterEach(cleanup);

const options = [
	{ value: "desc", label: "Newest first" },
	{ value: "asc", label: "Oldest first" },
] as const;

test("reports the chosen sort option", async () => {
	const onChange = vi.fn();
	function Sort() {
		const [value, setValue] =
			useState<(typeof options)[number]["value"]>("desc");
		return (
			<SortSelect
				label="Sort entries"
				value={value}
				options={options}
				onChange={(next) => {
					onChange(next);
					setValue(next);
				}}
			/>
		);
	}
	render(<Sort />);
	const user = userEvent.setup();
	await user.tab();
	await user.keyboard("{Enter}");
	await user.click(await screen.findByRole("option", { name: "Oldest first" }));
	expect(onChange).toHaveBeenCalledWith("asc");
	expect(
		screen.getByRole("combobox", { name: "Sort entries" }).textContent,
	).toContain("Oldest first");
});
