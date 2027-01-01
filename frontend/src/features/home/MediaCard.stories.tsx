import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { AlbumArt } from "#/components/AlbumArt";
import { cover, StoryProviders } from "#/stories/fixtures";
import {
	MediaCard,
	mediaCardArtClassName,
	mediaCardClassName,
} from "./MediaCard";

const action = fn();
const meta = {
	title: "Features/Home/MediaCard",
	component: MediaCard,
	decorators: [
		(Story) => (
			<StoryProviders>
				<div className={mediaCardClassName}>
					<Story />
				</div>
			</StoryProviders>
		),
	],
	args: {
		art: <AlbumArt url={cover} className={mediaCardArtClassName} />,
		title: "A track title",
		subtitle: "Artist name",
	},
} satisfies Meta<typeof MediaCard>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Cover: Story = {};
export const FallbackLongMetadata: Story = {
	args: {
		art: <AlbumArt className={mediaCardArtClassName} />,
		title: "A very long track title to demonstrate truncation",
		subtitle: "An artist with an especially long name",
	},
};
export const Select: Story = {
	render: (args) => (
		<button type="button" className="w-full text-left" onClick={action}>
			<MediaCard {...args} />
		</button>
	),
	play: async ({ canvasElement }) => {
		await userEvent.click(within(canvasElement).getByRole("button"));
		await expect(action).toHaveBeenCalled();
	},
};
export const Loading: Story = { render: () => <MediaCard.Skeleton /> };
