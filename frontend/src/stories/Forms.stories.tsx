import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { expect, fn, userEvent, within } from "storybook/test";
import { Button } from "#/components/ui/button";
import {
	CollectionFields,
	type CollectionFormValues,
} from "#/features/collections/CollectionFields";
import { CreateCollectionDialog } from "#/features/collections/CreateCollectionDialog";
import { CreatePlaylistDialog } from "#/features/home/CreatePlaylistDialog";
import { EditPlaylistDialog } from "#/features/home/EditPlaylistDialog";
import { RadioStationFormDialog } from "#/features/radio/RadioStationFormDialog";
import { EditTrackDialog } from "#/features/tracks/EditTrackDialog";
import { playlist, StoryProviders, station, track } from "./fixtures";

const action = fn();
const meta = {
	title: "Features/Forms",
	decorators: [
		(Story) => (
			<StoryProviders>
				<Story />
			</StoryProviders>
		),
	],
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;
function Fields() {
	const form = useForm<CollectionFormValues>({
		defaultValues: { type: "album", name: "", description: "" },
	});
	return (
		<form className="w-96" onSubmit={form.handleSubmit(action)}>
			<CollectionFields control={form.control} />
			<Button type="submit">Submit</Button>
		</form>
	);
}
export const CollectionForm: Story = { render: () => <Fields /> };
function CreateCollection({
	pending = false,
	error,
}: {
	pending?: boolean;
	error?: string;
}) {
	const [open, setOpen] = useState(true);
	return (
		<>
			<Button onClick={() => setOpen(true)}>Open</Button>
			<CreateCollectionDialog
				open={open}
				onOpenChange={setOpen}
				onSubmit={action}
				isSubmitting={pending}
				isRetry={false}
				error={error}
			/>
		</>
	);
}
export const CreateAlbumOrShow: Story = { render: () => <CreateCollection /> };
export const CreateCollectionError: Story = {
	render: () => <CreateCollection error="Could not create collection." />,
};
export const CreateCollectionPending: Story = {
	render: () => <CreateCollection pending />,
};
function CreatePlaylist({
	pending = false,
	error,
}: {
	pending?: boolean;
	error?: string;
}) {
	const [open, setOpen] = useState(true);
	return (
		<>
			<Button onClick={() => setOpen(true)}>Open</Button>
			<CreatePlaylistDialog
				open={open}
				onOpenChange={setOpen}
				onSubmit={action}
				isSubmitting={pending}
				error={error}
			/>
		</>
	);
}
export const NewPlaylist: Story = { render: () => <CreatePlaylist /> };
export const NewPlaylistError: Story = {
	render: () => <CreatePlaylist error="Could not create playlist." />,
};
export const NewPlaylistPending: Story = {
	render: () => <CreatePlaylist pending />,
};
function EditPlaylist({
	pending = false,
	error,
}: {
	pending?: boolean;
	error?: string;
}) {
	const [open, setOpen] = useState(true);
	return (
		<>
			<Button onClick={() => setOpen(true)}>Open</Button>
			<EditPlaylistDialog
				playlist={playlist}
				open={open}
				onOpenChange={setOpen}
				onSubmit={action}
				pending={pending}
				error={error}
			/>
		</>
	);
}
export const PlaylistEdit: Story = { render: () => <EditPlaylist /> };
export const PlaylistEditError: Story = {
	render: () => <EditPlaylist error="Could not save playlist." />,
};
export const PlaylistEditPending: Story = {
	render: () => <EditPlaylist pending />,
};
function EditTrack({
	pending = false,
	error,
}: {
	pending?: boolean;
	error?: string;
}) {
	const [open, setOpen] = useState(true);
	return (
		<>
			<Button onClick={() => setOpen(true)}>Open</Button>
			<EditTrackDialog
				track={track}
				open={open}
				onOpenChange={setOpen}
				onSubmit={action}
				pending={pending}
				error={error}
			/>
		</>
	);
}
export const TrackEdit: Story = { render: () => <EditTrack /> };
export const TrackEditError: Story = {
	render: () => <EditTrack error="Could not save track." />,
};
export const TrackEditPending: Story = { render: () => <EditTrack pending /> };
const initialValues = { name: station.name, stream_url: station.stream_url };
function RadioForm({
	pending = false,
	error,
}: {
	pending?: boolean;
	error?: Error;
}) {
	const [open, setOpen] = useState(true);
	return (
		<>
			<Button onClick={() => setOpen(true)}>Open</Button>
			<RadioStationFormDialog
				open={open}
				title="Edit radio station"
				submitLabel="Save changes"
				pendingLabel="Saving..."
				initialValues={initialValues}
				mutation={{
					isPending: pending,
					error: error ?? null,
					mutate: action,
					reset: action,
				}}
				onClose={() => setOpen(false)}
			/>
		</>
	);
}
export const RadioEdit: Story = { render: () => <RadioForm /> };
export const RadioError: Story = {
	render: () => <RadioForm error={new Error("Could not save station.")} />,
};
export const RadioPending: Story = { render: () => <RadioForm pending /> };

export const PlaylistValidation: Story = {
	render: () => <CreatePlaylist />,
	play: async () => {
		const page = within(document.body);
		await userEvent.click(
			await page.findByRole("button", { name: "Create playlist" }),
		);
		await expect(
			await page.findByText("Please enter a playlist name"),
		).toBeVisible();
		await userEvent.type(page.getByLabelText("Name"), "Road trip");
		await userEvent.click(
			page.getByRole("button", { name: "Create playlist" }),
		);
		await expect(action).toHaveBeenCalled();
	},
};
