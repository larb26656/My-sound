import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { FilterButton } from "./FilterButton";
import { Input } from "./ui/input";

function Filter({
	mode = "apply",
	disabled = false,
}: {
	mode?: "instant" | "apply";
	disabled?: boolean;
}) {
	const [query, setQuery] = useState("");
	const [draft, setDraft] = useState(query);
	return (
		<div className="flex justify-end p-4">
			<FilterButton
				mode={mode}
				active={query.trim() !== ""}
				disabled={disabled}
				onClear={() => {
					setDraft("");
					setQuery("");
				}}
				onApply={() => setQuery(draft)}
				onCancel={() => setDraft(query)}
				onOpenChange={(open) => {
					if (open) setDraft(query);
				}}
			>
				<div className="grid gap-2 text-sm">
					<p className="font-medium">Search</p>
					<Input
						value={draft}
						aria-label="Search"
						placeholder="Search"
						onChange={(event) => setDraft(event.target.value)}
					/>
				</div>
			</FilterButton>
		</div>
	);
}

const meta = {
	title: "Components/FilterButton",
} satisfies Meta;

export default meta;
type Story = StoryObj<typeof meta>;

export const Apply: Story = { render: () => <Filter /> };
export const Instant: Story = { render: () => <Filter mode="instant" /> };
export const Disabled: Story = { render: () => <Filter disabled /> };
export const Mobile: Story = {
	render: () => <Filter />,
	parameters: { viewport: { defaultViewport: "mobile1" } },
};
