import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { CollectionRow } from "#/features/collections/CollectionRow";
import { PlaylistRow } from "#/features/home/PlaylistRow";
import { RadioStationRow } from "#/features/radio/RadioStationRow";
import {
	album,
	cover,
	playlist,
	StoryProviders,
	station,
	track,
} from "#/stories/fixtures";
import { TrackListItem } from "./TrackListItem";

const meta = {
	title: "Features/Rows Overview",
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
export const AllRows: Story = {
	render: () => (
		<div className="space-y-5">
			<section>
				<h2 className="mb-2 text-sm text-muted-foreground">Track</h2>
				<ul>
					<TrackListItem
						track={{ ...track, display_cover_url: cover }}
						onPlay={fn()}
						onEdit={fn()}
						onDelete={fn()}
						onAddToPlaylist={fn()}
					/>
				</ul>
			</section>
			<section>
				<h2 className="mb-2 text-sm text-muted-foreground">Playlist</h2>
				<ul>
					<PlaylistRow playlist={{ ...playlist, cover_url: cover }} />
				</ul>
			</section>
			<section>
				<h2 className="mb-2 text-sm text-muted-foreground">Collection</h2>
				<ul>
					<CollectionRow collection={{ ...album, cover_url: cover }} />
				</ul>
			</section>
			<section>
				<h2 className="mb-2 text-sm text-muted-foreground">Radio station</h2>
				<ul>
					<RadioStationRow
						station={station}
						onPlay={fn()}
						onEdit={fn()}
						onEditCover={fn()}
						onDelete={fn()}
					/>
				</ul>
			</section>
		</div>
	),
};
