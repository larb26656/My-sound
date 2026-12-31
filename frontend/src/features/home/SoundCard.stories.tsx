import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { cover, StoryProviders, track } from "#/stories/fixtures";
import { SoundCard } from "./SoundCard";

const action = fn();
const meta = {
	title: "Features/Home/SoundCard",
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
export const Cover: Story = {
	render: () => (
		<SoundCard
			sound={{ ...track, display_cover_url: cover }}
			onSelect={action}
		/>
	),
};
export const FallbackLongMetadata: Story = {
	render: () => (
		<SoundCard
			sound={{
				...track,
				title: "A very long track title to demonstrate truncation",
				artist: "An artist with an especially long name",
			}}
			onSelect={action}
		/>
	),
};

export const Select: Story = {
	render: () => <SoundCard sound={track} onSelect={action} />,
	play: async ({ canvasElement }) => {
		await userEvent.click(within(canvasElement).getByRole("button"));
		await expect(action).toHaveBeenCalledWith(track);
	},
};

export const Loading: Story = { render: () => <SoundCard.Skeleton /> };
