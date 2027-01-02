import type { Meta, StoryObj } from "@storybook/react-vite";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { within } from "storybook/test";
import { trackKeys } from "#/lib/query-keys";
import { TrackNoteDialog } from "./TrackNoteDialog";

const client = new QueryClient({
	defaultOptions: { queries: { staleTime: Infinity } },
});
client.setQueryData(trackKeys.note("story"), {
	content: `# Listening notes\n\nA [reference](https://example.com) and a few ideas.\n\n${"A longer paragraph for testing scrolling on mobile.\n\n".repeat(20)}`,
});
const meta = {
	title: "Tracks/TrackNoteDialog",
	component: TrackNoteDialog,
	args: { id: "story", onClose: () => {} },
	decorators: [
		(Story) => (
			<QueryClientProvider client={client}>
				<Story />
			</QueryClientProvider>
		),
	],
} satisfies Meta<typeof TrackNoteDialog>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Mobile: Story = {
	parameters: { viewport: { defaultViewport: "mobile1" } },
};
export const MobileEdit: Story = {
	...Mobile,
	play: async ({ canvasElement, userEvent }) => {
		await userEvent.click(
			within(canvasElement.ownerDocument.body).getByRole("button", {
				name: "Edit",
			}),
		);
	},
};
