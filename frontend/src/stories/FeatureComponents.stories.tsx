import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { fn } from "storybook/test";
import { Button } from "#/components/ui/button";
import { CollectionArt } from "#/features/collections/CollectionArt";
import { CollectionDetail } from "#/features/collections/CollectionDetail";
import { CollectionReorderButtons } from "#/features/collections/CollectionReorderButtons";
import { CollectionRow } from "#/features/collections/CollectionRow";
import { CollectionSortControls } from "#/features/collections/CollectionSortControls";
import type { CollectionSort } from "#/features/collections/collection-sort";
import { RefreshError } from "#/features/collections/RefreshError";
import { SuccessNotice } from "#/features/collections/SuccessNotice";
import { PlaylistActions } from "#/features/home/PlaylistActions";
import { PlaylistDetail } from "#/features/home/PlaylistDetail";
import { PlaylistRow } from "#/features/home/PlaylistRow";
import { PlaylistSection } from "#/features/home/PlaylistSection";
import { RecentSoundsSection } from "#/features/home/RecentSoundsSection";
import { SoundCard } from "#/features/home/SoundCard";
import { LiveIndicator } from "#/features/player/LiveIndicator";
import { RadioStationRow } from "#/features/radio/RadioStationRow";
import { TrackListItem } from "#/features/tracks/TrackListItem";
import { TrackRow } from "#/features/tracks/TrackRow";
import {
	album,
	playlist,
	StoryProviders,
	show,
	station,
	track,
} from "./fixtures";

const action = fn();
const meta = {
	title: "Features/Presentational",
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

export const CollectionArtwork: Story = {
	render: () => (
		<div className="flex gap-4">
			<CollectionArt collection={album} className="size-28 rounded-xl" />
			<CollectionArt collection={show} className="size-28 rounded-xl" />
			<CollectionArt
				collection={{ ...album, cover_url: "/missing-cover.png" }}
				className="size-28 rounded-xl"
			/>
		</div>
	),
};
export const AlbumDetail: Story = {
	render: () => (
		<CollectionDetail
			collection={album}
			actions={<Button variant="outline">Edit album</Button>}
		/>
	),
};
export const ShowDetail: Story = {
	render: () => (
		<CollectionDetail collection={{ ...show, description: null }} />
	),
};
export const CollectionRows: Story = {
	render: () => (
		<ul>
			<CollectionRow collection={album} />
			<CollectionRow
				collection={{
					...show,
					name: "A very long show title that should truncate gracefully in a narrow row",
				}}
			/>
		</ul>
	),
};
function SortHarness({ disabled = false }: { disabled?: boolean }) {
	const [sort, setSort] = useState<CollectionSort>({
		by: "titleSort",
		direction: "asc",
	});
	return (
		<CollectionSortControls
			sort={sort}
			disabled={disabled}
			onChange={(next) => {
				action(next);
				setSort(next);
			}}
		/>
	);
}
export const SortControls: Story = {
	render: () => (
		<div className="space-y-4">
			<SortHarness />
			<SortHarness disabled />
		</div>
	),
};
export const ReorderControls: Story = {
	render: () => (
		<div className="flex gap-5">
			{[0, 1, 2].map((index) => (
				<CollectionReorderButtons
					key={index}
					trackId={`${index}`}
					title={`Track ${index + 1}`}
					index={index}
					count={3}
					busy={false}
					onMove={action}
				/>
			))}
			<CollectionReorderButtons
				trackId="busy"
				title="Busy"
				index={1}
				count={3}
				busy
				onMove={action}
			/>
		</div>
	),
};
export const Notices: Story = {
	render: () => (
		<div className="space-y-3">
			<RefreshError subject="tracks" retrying={false} onRetry={action} />
			<RefreshError subject="tracks" retrying onRetry={action} />
			<SuccessNotice message="Album updated." onDismiss={action} />
		</div>
	),
};
export const SoundCards: Story = {
	render: () => (
		<div className="flex gap-4">
			<SoundCard sound={track} onSelect={action} />
			<SoundCard
				sound={{
					...track,
					title: "A very long track title to demonstrate truncation",
					artist: "An artist with an especially long name",
				}}
				onSelect={action}
			/>
		</div>
	),
};
export const PlaylistRows: Story = {
	render: () => (
		<ul>
			<PlaylistRow playlist={playlist} />
			<PlaylistRow
				playlist={{
					...playlist,
					id: undefined,
					name: "A playlist with a very long name and no link",
				}}
			/>
		</ul>
	),
};
export const PlaylistWithTracks: Story = {
	render: () => (
		<PlaylistDetail
			playlist={playlist}
			tracks={[track]}
			onPlay={action}
			onShuffle={action}
			onSelectTrack={action}
		/>
	),
};
export const EmptyPlaylist: Story = {
	render: () => (
		<PlaylistDetail
			playlist={playlist}
			tracks={[]}
			onPlay={action}
			onShuffle={action}
			onSelectTrack={action}
		/>
	),
};
export const PlaylistOptions: Story = {
	render: () => (
		<PlaylistActions
			onEdit={action}
			onEditCover={action}
			onAddTracks={action}
		/>
	),
};
export const TrackRows: Story = {
	render: () => (
		<ul>
			<TrackRow track={track} detail="Album · Night Drive">
				<Button onClick={action}>Select</Button>
			</TrackRow>
			<TrackListItem
				track={track}
				onPlay={action}
				onEdit={action}
				onDelete={action}
				onAddToPlaylist={action}
			/>
			<TrackListItem
				track={{ ...track, id: undefined }}
				onPlay={action}
				onEdit={action}
				onDelete={action}
				onAddToPlaylist={action}
			/>
		</ul>
	),
};
export const RadioRows: Story = {
	render: () => (
		<ul>
			<RadioStationRow
				station={station}
				onPlay={action}
				onEdit={action}
				onDelete={action}
			/>
			<RadioStationRow
				station={{
					...station,
					name: "A very long station name that should truncate in a narrow row",
				}}
				onPlay={action}
				onEdit={action}
				onDelete={action}
			/>
		</ul>
	),
};
export const Live: Story = { render: () => <LiveIndicator /> };
export const SectionsPopulated: Story = {
	render: () => (
		<div className="space-y-8">
			<PlaylistSection
				playlists={[playlist]}
				isPending={false}
				isError={false}
				onRetry={action}
				onCreate={action}
			/>
			<RecentSoundsSection
				sounds={[track]}
				isPending={false}
				isError={false}
				onRetry={action}
				onSelect={action}
			/>
		</div>
	),
};
export const SectionsEmpty: Story = {
	render: () => (
		<div className="space-y-8">
			<PlaylistSection
				playlists={[]}
				isPending={false}
				isError={false}
				onRetry={action}
				onCreate={action}
			/>
			<RecentSoundsSection
				sounds={[]}
				isPending={false}
				isError={false}
				onRetry={action}
				onSelect={action}
			/>
		</div>
	),
};
export const SectionsLoading: Story = {
	render: () => (
		<div className="space-y-8">
			<PlaylistSection
				playlists={[]}
				isPending
				isError={false}
				onRetry={action}
				onCreate={action}
			/>
			<RecentSoundsSection
				sounds={[]}
				isPending
				isError={false}
				onRetry={action}
				onSelect={action}
			/>
		</div>
	),
};
export const SectionsError: Story = {
	render: () => (
		<div className="space-y-8">
			<PlaylistSection
				playlists={[]}
				isPending={false}
				isError
				onRetry={action}
				onCreate={action}
			/>
			<RecentSoundsSection
				sounds={[]}
				isPending={false}
				isError
				onRetry={action}
				onSelect={action}
			/>
		</div>
	),
};
