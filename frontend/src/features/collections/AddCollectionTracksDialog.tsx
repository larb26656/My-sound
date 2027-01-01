import { useState } from "react";
import { ErrorState } from "#/components/ErrorState";
import { Button } from "#/components/ui/button";
import { Checkbox } from "#/components/ui/checkbox";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { Input } from "#/components/ui/input";
import { toastManager } from "#/components/ui/toaster";
import { TrackRow } from "#/features/tracks/TrackRow";
import { useAddTracksToCollection, useTracks } from "#/hooks/queries";
import { isApiError } from "#/lib/api";
import type { CollectionDetail } from "#/lib/api/collections";
import type { TrackCollection } from "#/lib/api/tracks";
import { collectionTypeInfo, countItems } from "./collection-types";

type Candidate = {
	id: string;
	title: string;
	artist: string;
	collection: TrackCollection | null;
};

type Props = {
	collection: CollectionDetail;
	/** Called on close with the number of Tracks added in this session. */
	onClose: (added: number) => void;
};

/** Mount to open; unmounting discards the selection. */
export function AddCollectionTracksDialog({ collection, onClose }: Props) {
	const { items, noun } = collectionTypeInfo[collection.type];
	const query = useTracks(50);
	const addTracks = useAddTracksToCollection(collection.id);
	const [search, setSearch] = useState("");
	const [selected, setSelected] = useState<string[]>([]);
	const [added, setAdded] = useState(0);
	// The exact changes shown for confirmation, so a move never leaves a
	// Collection other than the one the listener was warned about.
	const [review, setReview] = useState<Candidate[]>();

	const members = new Set(collection.tracks.map((track) => track.id));
	const available: Candidate[] = (
		query.data?.pages.flatMap((page) => page.tracks) ?? []
	).flatMap((track) =>
		track.id &&
		track.state === "ready" &&
		!members.has(track.id) &&
		track.collection?.id !== collection.id
			? [
					{
						id: track.id,
						title: track.title || "Untitled track",
						artist: track.artist || "Unknown artist",
						collection: track.collection ?? null,
					},
				]
			: [],
	);
	const chosen = selected.flatMap(
		(id) => available.find((track) => track.id === id) ?? [],
	);
	const needle = search.trim().toLocaleLowerCase();
	const filtered = available.filter((track) =>
		`${track.title} ${track.artist}`.toLocaleLowerCase().includes(needle),
	);
	const moves = review?.filter((track) => track.collection) ?? [];

	function toggle(id: string) {
		setSelected((current) =>
			current.includes(id)
				? current.filter((item) => item !== id)
				: [...current, id],
		);
	}

	function submit(batch: Candidate[]) {
		let total = added;
		addTracks.mutate(
			{
				inputs: batch.map((track) => ({
					track_id: track.id,
					...(track.collection && {
						move_from_collection_id: track.collection.id,
					}),
				})),
				onAdded: (id) => {
					total += 1;
					setAdded(total);
					setSelected((current) => current.filter((item) => item !== id));
				},
			},
			{
				onSuccess: () => onClose(total),
				onError: (error) => {
					setReview(undefined);
					const message =
						isApiError(error) && error.code === "TRACK_IN_ANOTHER_COLLECTION"
							? "A selected track is now in another collection. Review your selection and try again."
							: error.message;
					toastManager.add({
						type: "error",
						title: "Could not add tracks.",
						description: `${total > 0 ? `${countItems(collection.type, total)} added. ` : ""}${message}`,
					});
				},
			},
		);
	}

	function proceed() {
		addTracks.reset();
		if (chosen.some((track) => track.collection)) setReview(chosen);
		else submit(chosen);
	}

	return (
		<Dialog
			open
			onOpenChange={(open) => {
				if (!open && !addTracks.isPending) onClose(added);
			}}
		>
			<DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
				{review ? (
					<>
						<DialogHeader>
							<DialogTitle>
								Move {countItems(collection.type, moves.length)} here?
							</DialogTitle>
							<DialogDescription className="break-words">
								{`A track can belong to only one collection. Moving to "${collection.name}" removes it from its current one.`}
							</DialogDescription>
						</DialogHeader>
						<ul className="max-h-72 space-y-2 overflow-y-auto rounded-lg border p-3">
							{moves.map(
								(track) =>
									track.collection && (
										<li key={track.id} className="break-words">
											{`"${track.title}" will leave the ${collectionTypeInfo[track.collection.type].noun} "${track.collection.name}".`}
										</li>
									),
							)}
						</ul>
						<DialogFooter>
							<Button
								variant="outline"
								disabled={addTracks.isPending}
								onClick={() => setReview(undefined)}
							>
								Back
							</Button>
							<Button
								disabled={addTracks.isPending}
								onClick={() => submit(review)}
							>
								{addTracks.isPending ? "Moving..." : "Move here"}
							</Button>
						</DialogFooter>
					</>
				) : (
					<>
						<DialogHeader>
							<DialogTitle>Add {items}</DialogTitle>
							<DialogDescription>
								Choose tracks from your library for this {noun}.
							</DialogDescription>
						</DialogHeader>
						<Input
							aria-label="Search tracks"
							placeholder="Search titles or artists"
							value={search}
							onChange={(event) => setSearch(event.target.value)}
						/>
						<div className="max-h-72 min-w-0 overflow-y-auto rounded-lg border">
							{query.isPending ? (
								<div>
									<output className="sr-only">Loading tracks...</output>
									<ul aria-hidden="true" className="space-y-2 p-4">
										{["one", "two", "three", "four"].map((i) => (
											<TrackRow.Skeleton key={i} />
										))}
									</ul>
								</div>
							) : !query.data ? (
								<ErrorState
									size="compact"
									error={query.error ?? "Could not load tracks."}
									title="Could not load tracks"
									message="Please try again."
									action={
										<Button
											variant="outline"
											onClick={() => void query.refetch()}
										>
											Try again
										</Button>
									}
								/>
							) : available.length === 0 ? (
								<p className="p-4 text-muted-foreground">
									{query.hasNextPage
										? "No tracks available on this page."
										: "No tracks available to add."}
								</p>
							) : filtered.length === 0 ? (
								<p className="p-4 text-muted-foreground">
									No tracks match your search.
								</p>
							) : (
								<ul className="divide-y">
									{filtered.map((track) => (
										<li key={track.id}>
											<label
												htmlFor={`collection-track-${track.id}`}
												className="flex cursor-pointer items-center gap-3 p-3 hover:bg-muted/60"
											>
												<Checkbox
													id={`collection-track-${track.id}`}
													checked={selected.includes(track.id)}
													disabled={addTracks.isPending}
													onCheckedChange={() => toggle(track.id)}
												/>
												<span className="min-w-0 flex-1">
													<span className="block truncate font-medium">
														{track.title}
													</span>
													<span className="block truncate text-xs text-muted-foreground">
														{track.artist}
													</span>
													{track.collection && (
														<span className="block truncate text-xs text-muted-foreground">
															{`In ${collectionTypeInfo[track.collection.type].noun}: ${track.collection.name}`}
														</span>
													)}
												</span>
											</label>
										</li>
									))}
								</ul>
							)}
						</div>
						{query.isFetchNextPageError && (
							<p role="alert" className="text-destructive">
								Could not load more tracks. Please try again.
							</p>
						)}
						{query.hasNextPage && (
							<Button
								variant="outline"
								disabled={query.isFetchingNextPage}
								onClick={() => void query.fetchNextPage()}
							>
								{query.isFetchingNextPage ? "Loading..." : "Load more tracks"}
							</Button>
						)}
						<DialogFooter>
							<Button
								variant="outline"
								disabled={addTracks.isPending}
								onClick={() => onClose(added)}
							>
								{added > 0 ? "Done" : "Cancel"}
							</Button>
							<Button
								disabled={addTracks.isPending || chosen.length === 0}
								onClick={proceed}
							>
								{addTracks.isPending
									? "Adding..."
									: `Add ${chosen.length ? countItems(collection.type, chosen.length) : items}`}
							</Button>
						</DialogFooter>
					</>
				)}
			</DialogContent>
		</Dialog>
	);
}
