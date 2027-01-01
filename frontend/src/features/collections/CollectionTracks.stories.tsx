import type { Meta, StoryObj } from "@storybook/react-vite";
import { useEffect } from "react";
import { expect, userEvent, within } from "storybook/test";
import { usePlayerStore } from "#/stores/player";
import { album, StoryProviders, show } from "#/stories/fixtures";
import { MockApi, populated } from "#/stories/MockApi";
import { CollectionTracks } from "./CollectionTracks";

function ResetPlayer({ children }: { children: React.ReactNode }) {
	useEffect(() => {
		const reset = () =>
			usePlayerStore.setState({
				track: null,
				radioStation: null,
				radioConnection: null,
				url: null,
				status: "idle",
				playing: false,
				currentTime: 0,
				duration: 0,
			});
		reset();
		return reset;
	}, []);
	return <>{children}</>;
}
const meta = {
	title: "Features/Collections/CollectionTracks",
	decorators: [
		(Story, context) => (
			<MockApi reorder={context.parameters.reorder}>
				<ResetPlayer>
					<StoryProviders>
						<div className="w-[min(90vw,600px)]">
							<Story />
						</div>
					</StoryProviders>
				</ResetPlayer>
			</MockApi>
		),
	],
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;
export const Album: Story = {
	render: () => <CollectionTracks collection={populated} />,
};
export const Show: Story = {
	render: () => (
		<CollectionTracks
			collection={{
				...populated,
				...show,
				track_ids: populated.track_ids,
				tracks: populated.tracks,
			}}
		/>
	),
};
export const Empty: Story = {
	render: () => <CollectionTracks collection={album} />,
};
export const RefreshFailed: Story = {
	render: () => <CollectionTracks collection={populated} pageRefreshFailed />,
};
export const Refreshing: Story = {
	render: () => (
		<CollectionTracks collection={populated} pageRefreshFailed pageRefreshing />
	),
};

const moveTrack = async (canvasElement: HTMLElement) => {
	const canvas = within(canvasElement);
	await userEvent.click(await canvas.findByRole("button", { name: "Reorder" }));
	await userEvent.click(
		canvas.getByRole("button", { name: "Move Midnight City down" }),
	);
	return canvas;
};
export const ReorderPending: Story = {
	parameters: { reorder: "pending" },
	render: () => <CollectionTracks collection={populated} />,
	play: async ({ canvasElement }) => {
		const canvas = await moveTrack(canvasElement);
		await expect(await canvas.findByText("Saving order...")).toBeVisible();
	},
};
export const ReorderError: Story = {
	parameters: { reorder: "error" },
	render: () => <CollectionTracks collection={populated} />,
	play: async ({ canvasElement }) => {
		const canvas = await moveTrack(canvasElement);
		await expect(await canvas.findByRole("alert")).toBeVisible();
	},
};
