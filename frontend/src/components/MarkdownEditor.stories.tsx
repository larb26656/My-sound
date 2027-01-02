import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { MarkdownEditor } from "./MarkdownEditor";

const meta = {
	title: "Components/MarkdownEditor",
	component: MarkdownEditor,
	render: ({ value }) => {
		const [draft, setDraft] = useState(value);
		return (
			<div className="max-w-2xl p-4">
				<MarkdownEditor value={draft} onChange={setDraft} />
			</div>
		);
	},
	args: {
		value:
			"# Track notes\n\nA [link](https://example.com) and **bold text**.\n\n| Item | Detail |\n| --- | --- |\n| One | Two |\n\n```js\nconsole.log('hello')\n```",
		onChange: () => {},
	},
} satisfies Meta<typeof MarkdownEditor>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Representative: Story = {};
export const Empty: Story = { args: { value: "" } };
export const Long: Story = {
	args: { value: "A long note.\n\n".repeat(100) },
	parameters: { viewport: { defaultViewport: "mobile1" } },
};
export const Source: Story = {
	play: async ({ canvas, userEvent }) => {
		await userEvent.click(
			canvas.getByRole("button", { name: "Markdown source" }),
		);
	},
};
