import { CircleMinus, Play, Plus, X } from "lucide-react";
import { useState } from "react";
import { Button } from "#/components/ui/button";
import { TrackRow } from "#/features/tracks/TrackRow";
import type { CollectionDetail, CollectionTrack } from "#/lib/api/collections";
import { usePlayerStore } from "#/stores/player";
import { AddCollectionTracksDialog } from "./AddCollectionTracksDialog";
import { collectionTypeInfo, countItems } from "./collection-types";
import { RemoveCollectionTrackDialog } from "./RemoveCollectionTrackDialog";

export function CollectionTracks({
	collection,
}: {
	collection: CollectionDetail;
}) {
	const { noun, items, itemsHeading } = collectionTypeInfo[collection.type];
	const selectTrack = usePlayerStore((state) => state.selectTrack);
	const [adding, setAdding] = useState(false);
	const [removing, setRemoving] = useState<CollectionTrack>();
	const [confirmation, setConfirmation] = useState<string>();

	return (
		<section aria-labelledby="collection-tracks-heading" className="space-y-3">
			<div className="flex items-center justify-between gap-3">
				<h3 id="collection-tracks-heading" className="text-base font-semibold">
					{itemsHeading}
				</h3>
				<Button
					variant="outline"
					onClick={() => {
						setConfirmation(undefined);
						setAdding(true);
					}}
				>
					<Plus data-icon="inline-start" aria-hidden="true" />
					Add {items}
				</Button>
			</div>
			{confirmation && (
				<div className="flex items-center justify-between gap-3 rounded-xl bg-muted py-2 pr-2 pl-4">
					<output className="min-w-0 text-sm break-words">
						{confirmation}
					</output>
					<Button
						variant="ghost"
						size="icon-sm"
						aria-label="Dismiss"
						onClick={() => setConfirmation(undefined)}
					>
						<X />
					</Button>
				</div>
			)}
			{collection.tracks.length === 0 ? (
				<div className="rounded-xl border border-dashed px-4 py-8 text-center">
					<p className="text-sm font-medium">
						No {items} in this {noun}
					</p>
					<p className="mt-1 text-sm text-muted-foreground">
						Add tracks from your library to listen to them here.
					</p>
				</div>
			) : (
				<ul className="space-y-2 sm:space-y-1">
					{collection.tracks.map((track) => (
						<TrackRow key={track.id} track={track}>
							<div className="flex shrink-0 items-center">
								<Button
									variant="ghost"
									size="icon-lg"
									aria-label={`Play ${track.title}`}
									onClick={() => void selectTrack(track)}
								>
									<Play className="size-4" />
								</Button>
								<Button
									variant="ghost"
									size="icon-lg"
									aria-label={`Remove ${track.title}`}
									onClick={() => {
										setConfirmation(undefined);
										setRemoving(track);
									}}
								>
									<CircleMinus className="size-4" />
								</Button>
							</div>
						</TrackRow>
					))}
				</ul>
			)}
			{adding && (
				<AddCollectionTracksDialog
					collection={collection}
					onClose={(added) => {
						setAdding(false);
						if (added > 0) {
							setConfirmation(
								`Added ${countItems(collection.type, added)} to "${collection.name}".`,
							);
						}
					}}
				/>
			)}
			{removing && (
				<RemoveCollectionTrackDialog
					collection={collection}
					track={removing}
					onClose={() => setRemoving(undefined)}
					onRemoved={() => {
						setRemoving(undefined);
						setConfirmation(
							`Removed "${removing.title}" from "${collection.name}".`,
						);
					}}
				/>
			)}
		</section>
	);
}
