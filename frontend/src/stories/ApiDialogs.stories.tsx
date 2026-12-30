import type { Meta, StoryObj } from "@storybook/react-vite";
import { cloneElement, type ReactElement, useState } from "react";
import { fn } from "storybook/test";
import { Button } from "#/components/ui/button";
import { AddCollectionTracksDialog } from "#/features/collections/AddCollectionTracksDialog";
import { CollectionActions } from "#/features/collections/CollectionActions";
import { CollectionTracks } from "#/features/collections/CollectionTracks";
import { DeleteCollectionDialog } from "#/features/collections/DeleteCollectionDialog";
import { EditCollectionDialog } from "#/features/collections/EditCollectionDialog";
import { RemoveCollectionTrackDialog } from "#/features/collections/RemoveCollectionTrackDialog";
import { AddTracksDialog } from "#/features/home/AddTracksDialog";
import { CreateRadioStationDialog } from "#/features/radio/CreateRadioStationDialog";
import { DeleteRadioStationDialog } from "#/features/radio/DeleteRadioStationDialog";
import { EditRadioStationDialog } from "#/features/radio/EditRadioStationDialog";
import { AddTrackToPlaylistDialog } from "#/features/tracks/AddTrackToPlaylistDialog";
import { CreateTrackDialog } from "#/features/tracks/CreateTrackDialog";
import type { CollectionTrack } from "#/lib/api/collections";
import { album, StoryProviders, show, station, track } from "./fixtures";
import { MockApi, type Mode } from "./MockApi";

const action = fn();
const member: CollectionTrack = {
	id: "track-1",
	title: "Midnight City",
	artist: "The Night Owls",
	state: "ready",
	cover_url: null,
	display_cover_url: null,
	added_at: "2026-01-01T00:00:00Z",
	duration_seconds: 220,
	position: 0,
};
const populated = {
	...album,
	tracks: [
		member,
		{ ...member, id: "track-2", title: "After Hours", position: 1 },
	],
};
function Harness({
	children,
	mode,
}: {
	children: ReactElement<Record<string, unknown>>;
	mode?: Mode;
}) {
	const [open, setOpen] = useState(true);
	return (
		<MockApi mode={mode}>
			<StoryProviders>
				{open ? (
					cloneElement(children, {
						...(children.props.onClose
							? {
									onClose: (...args: unknown[]) => {
										action(...args);
										setOpen(false);
									},
								}
							: {}),
						...(children.props.onOpenChange
							? {
									onOpenChange: (next: boolean) => {
										action(next);
										setOpen(next);
									},
								}
							: {}),
						...(children.props.onSaved
							? {
									onSaved: (...args: unknown[]) => {
										action(...args);
										setOpen(false);
									},
								}
							: {}),
						...(children.props.onRemoved
							? {
									onRemoved: (...args: unknown[]) => {
										action(...args);
										setOpen(false);
									},
								}
							: {}),
					})
				) : (
					<Button onClick={() => setOpen(true)}>Open</Button>
				)}
			</StoryProviders>
		</MockApi>
	);
}
const meta = { title: "Features/API dialogs" } satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;
export const EditCollection: Story = {
	render: () => (
		<Harness>
			<EditCollectionDialog
				collection={album}
				onClose={action}
				onSaved={action}
			/>
		</Harness>
	),
};
export const DeleteAlbum: Story = {
	render: () => (
		<Harness>
			<DeleteCollectionDialog collection={populated} onClose={action} />
		</Harness>
	),
};
export const DeleteShow: Story = {
	render: () => (
		<Harness>
			<DeleteCollectionDialog collection={show} onClose={action} />
		</Harness>
	),
};
export const RemoveTrack: Story = {
	render: () => (
		<Harness>
			<RemoveCollectionTrackDialog
				collection={album}
				track={member}
				onClose={action}
				onRemoved={action}
			/>
		</Harness>
	),
};
export const AddCollectionTracks: Story = {
	render: () => (
		<Harness>
			<AddCollectionTracksDialog collection={album} onClose={action} />
		</Harness>
	),
};
export const AddCollectionTracksLoading: Story = {
	render: () => (
		<Harness mode="loading">
			<AddCollectionTracksDialog collection={album} onClose={action} />
		</Harness>
	),
};
export const AddCollectionTracksEmpty: Story = {
	render: () => (
		<Harness mode="empty">
			<AddCollectionTracksDialog collection={album} onClose={action} />
		</Harness>
	),
};
export const AddCollectionTracksError: Story = {
	render: () => (
		<Harness mode="error">
			<AddCollectionTracksDialog collection={album} onClose={action} />
		</Harness>
	),
};
export const CollectionActionButtons: Story = {
	render: () => (
		<Harness>
			<CollectionActions collection={populated} />
		</Harness>
	),
};
export const AlbumTracks: Story = {
	render: () => (
		<Harness>
			<CollectionTracks collection={populated} />
		</Harness>
	),
};
export const EmptyShowTracks: Story = {
	render: () => (
		<Harness>
			<CollectionTracks collection={show} />
		</Harness>
	),
};
export const FailedCollectionRefresh: Story = {
	render: () => (
		<Harness mode="error">
			<CollectionTracks collection={populated} pageRefreshFailed />
		</Harness>
	),
};
export const AddPlaylistTracks: Story = {
	render: () => (
		<Harness>
			<AddTracksDialog
				open
				onOpenChange={action}
				existingTrackIds={[]}
				onAdd={action}
				isAdding={false}
			/>
		</Harness>
	),
};
export const AddPlaylistTracksError: Story = {
	render: () => (
		<Harness mode="error">
			<AddTracksDialog
				open
				onOpenChange={action}
				existingTrackIds={[]}
				onAdd={action}
				isAdding={false}
			/>
		</Harness>
	),
};
export const AddTrackToPlaylist: Story = {
	render: () => (
		<Harness>
			<AddTrackToPlaylistDialog open track={track} onOpenChange={action} />
		</Harness>
	),
};
export const AddTrackToEmptyPlaylists: Story = {
	render: () => (
		<Harness mode="empty">
			<AddTrackToPlaylistDialog open track={track} onOpenChange={action} />
		</Harness>
	),
};
export const CreateTrack: Story = {
	render: () => (
		<Harness>
			<CreateTrackDialog open onOpenChange={action} />
		</Harness>
	),
};
export const CreateRadio: Story = {
	render: () => (
		<Harness>
			<CreateRadioStationDialog open onOpenChange={action} />
		</Harness>
	),
};
export const EditRadio: Story = {
	render: () => (
		<Harness>
			<EditRadioStationDialog station={station} onClose={action} />
		</Harness>
	),
};
export const DeleteRadio: Story = {
	render: () => (
		<Harness>
			<DeleteRadioStationDialog station={station} onClose={action} />
		</Harness>
	),
};
