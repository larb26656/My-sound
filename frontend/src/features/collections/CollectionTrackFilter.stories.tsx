import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { CollectionTrackFilter } from "./CollectionTrackFilter";

function Filter({ disabled = false }: { disabled?: boolean }) {
	const [query, setQuery] = useState("");
	return (
		<div className="flex justify-end p-4">
			<CollectionTrackFilter
				query={query}
				disabled={disabled}
				onChange={setQuery}
			/>
		</div>
	);
}

const meta = {
	title: "Features/Collections/CollectionTrackFilter",
} satisfies Meta;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { render: () => <Filter /> };
export const Disabled: Story = { render: () => <Filter disabled /> };
export const Active: Story = {
	render: () => {
		const [query, setQuery] = useState("night");
		return (
			<div className="flex justify-end p-4">
				<CollectionTrackFilter query={query} onChange={setQuery} />
			</div>
		);
	},
};
