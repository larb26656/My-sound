import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { playlist, StoryProviders } from "#/stories/fixtures";
import { PlaylistSection } from "./PlaylistSection";

const action = fn();
const meta = {
	title: "Features/Home/PlaylistSection",
	decorators: [
		(Story) => (
			<StoryProviders>
				<div className="w-[min(90vw,600px)]">
					<Story />
				</div>
			</StoryProviders>
		),
	],
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;
const renderSection = (
	playlists: (typeof playlist)[],
	isPending = false,
	isError = false,
) => (
	<PlaylistSection
		playlists={playlists}
		isPending={isPending}
		isError={isError}
		onRetry={action}
		onCreate={action}
	/>
);
export const Populated: Story = { render: () => renderSection([playlist]) };
export const Empty: Story = { render: () => renderSection([]) };
export const Loading: Story = { render: () => renderSection([], true) };
export const ErrorState: Story = {
	render: () => renderSection([], false, true),
};

export const Retry: Story = {
	render: () => renderSection([], false, true),
	play: async ({ canvasElement }) => {
		await userEvent.click(
			within(canvasElement).getByRole("button", { name: "Try again" }),
		);
		await expect(action).toHaveBeenCalled();
	},
};
