import type { Meta, StoryObj } from "@storybook/react-vite";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { TrackRow } from "#/features/tracks/TrackRow";
import { PlaylistRow } from "./PlaylistRow";

const meta = { title: "Features/Loading dialogs" } satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;
export const Tracks: Story = {
	render: () => (
		<Dialog open>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Add tracks</DialogTitle>
					<DialogDescription>Select tracks to add.</DialogDescription>
				</DialogHeader>
				<ul className="space-y-2 rounded-lg border p-4">
					<TrackRow.Skeleton />
					<TrackRow.Skeleton />
					<TrackRow.Skeleton />
				</ul>
			</DialogContent>
		</Dialog>
	),
};
export const Playlists: Story = {
	render: () => (
		<Dialog open>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Add track to playlist</DialogTitle>
					<DialogDescription>Choose where to add this track.</DialogDescription>
				</DialogHeader>
				<ul className="space-y-2">
					<PlaylistRow.Skeleton />
					<PlaylistRow.Skeleton />
					<PlaylistRow.Skeleton />
				</ul>
			</DialogContent>
		</Dialog>
	),
};
