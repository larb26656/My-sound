import { ArrowUpDown, Check, CircleMinus, Play, Plus } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { InfiniteScroll, nextPageQuery } from "#/components/InfiniteScroll";
import { SectionHeader } from "#/components/SectionHeader";
import { Button } from "#/components/ui/button";
import { toastManager } from "#/components/ui/toaster";
import { TrackRow } from "#/features/tracks/TrackRow";
import {
	useRefreshCollection,
	useReorderCollectionTracks,
	useSortedCollection,
} from "#/hooks/queries";
import { isApiError } from "#/lib/api";
import type { CollectionDetail, CollectionTrack } from "#/lib/api/collections";
import { usePlayerStore } from "#/stores/player";
import { AddCollectionTracksDialog } from "./AddCollectionTracksDialog";
import {
	CollectionReorderButtons,
	focusMoveButton,
	type MoveDirection,
} from "./CollectionReorderButtons";
import { CollectionSortControls } from "./CollectionSortControls";
import { CollectionTrackFilter } from "./CollectionTrackFilter";
import { filterCollectionTracks } from "./collection-filter";
import {
	defaultSort,
	describeSort,
	sortedValue,
	sortQuery,
} from "./collection-sort";
import { collectionTypeInfo, countItems } from "./collection-types";
import { RefreshError } from "./RefreshError";
import { RemoveCollectionTrackDialog } from "./RemoveCollectionTrackDialog";

type PageQuery = {
	hasNextPage: boolean;
	isFetchingNextPage: boolean;
	isFetchNextPageError: boolean;
	fetchNextPage: () => Promise<unknown>;
};

export function CollectionTracks({
	collection,
	pageRefreshFailed = false,
	pageRefreshing = false,
	manualPages,
}: {
	collection: CollectionDetail;
	/** Whether refreshing `collection` failed and whether it is being retried. */
	pageRefreshFailed?: boolean;
	pageRefreshing?: boolean;
	manualPages?: PageQuery;
}) {
	const { noun, items, itemsHeading } = collectionTypeInfo[collection.type];
	const selectTrack = usePlayerStore((state) => state.selectTrack);
	const [adding, setAdding] = useState(false);
	const [removing, setRemoving] = useState<CollectionTrack>();
	// Fixed for this visit, so a type change applies on the next opening.
	const [sort, setSort] = useState(() => defaultSort[collection.type]);
	const [query, setQuery] = useState("");
	const memberCount = collection.track_ids.length;
	const empty = memberCount === 0;
	const filtered = query.trim() !== "";
	const sorted = useSortedCollection(
		collection.id,
		empty ? undefined : sortQuery(sort),
	);
	const sortedPages = sorted.data?.pages ?? [];
	const sortedTracks = sortedPages.flatMap((page) => page.detail.tracks);
	const manual = sort.by === "manual";
	const refresh = useRefreshCollection(collection.id);
	const tracks = manual ? collection.tracks : sortedTracks;
	const visible = filterCollectionTracks(tracks, query);
	const pageQuery = manual ? manualPages : sorted;
	const [reorderMode, setReorderMode] = useState(false);
	const [moved, setMoved] = useState<string>();
	const reorder = useReorderCollectionTracks(collection.id);
	const canReorder = manual && !filtered && memberCount > 1;
	const reordering = reorderMode && canReorder;
	const loadingAll =
		reordering &&
		!!manualPages &&
		(manualPages.hasNextPage || manualPages.isFetchingNextPage);
	const loadingFilter =
		filtered &&
		!!pageQuery &&
		(pageQuery.hasNextPage || pageQuery.isFetchingNextPage);
	const listRef = useRef<HTMLUListElement>(null);
	const focusTarget = useRef<{
		id: string;
		direction: MoveDirection;
		to: number;
	}>(undefined);

	useEffect(() => {
		if (
			!reordering ||
			!manualPages?.hasNextPage ||
			manualPages.isFetchingNextPage
		)
			return;
		void manualPages.fetchNextPage();
	}, [reordering, manualPages]);

	useEffect(() => {
		if (!filtered || !pageQuery?.hasNextPage || pageQuery.isFetchingNextPage)
			return;
		void pageQuery.fetchNextPage();
	}, [filtered, pageQuery]);

	// Moving a row in the DOM can drop focus, so put it back on that row once
	// the saved order is rendered.
	useEffect(() => {
		const target = focusTarget.current;
		if (!target || reorder.isPending) return;
		if (reorder.isSuccess && collection.tracks[target.to]?.id !== target.id)
			return;
		focusTarget.current = undefined;
		focusMoveButton(listRef.current, target.id, target.direction);
	}, [reorder.isPending, reorder.isSuccess, collection.tracks]);

	function move(index: number, offset: -1 | 1) {
		if (reorder.isPending || loadingAll) return;
		const ids = [...collection.track_ids];
		const track = collection.tracks[index];
		const to = index + offset;
		[ids[index], ids[to]] = [ids[to], ids[index]];
		const atEdge = to === 0 || to === ids.length - 1;
		focusTarget.current = {
			id: track.id,
			direction: (atEdge ? -offset : offset) < 0 ? "up" : "down",
			to,
		};
		setMoved(undefined);
		reorder.mutate(
			{ track_ids: ids },
			{
				onSuccess: () =>
					setMoved(
						`Moved "${track.title}" to position ${to + 1}. Order saved.`,
					),
			},
		);
	}

	function resetReorderFeedback() {
		reorder.reset();
		setMoved(undefined);
	}

	return (
		<section aria-labelledby="collection-tracks-heading" className="space-y-3">
			<SectionHeader
				variant="subsection"
				id="collection-tracks-heading"
				title={itemsHeading}
				action={
					<Button
						variant="ghost"
						size="icon"
						aria-label={`Add ${items}`}
						disabled={reorder.isPending}
						onClick={() => {
							resetReorderFeedback();
							setAdding(true);
						}}
					>
						<Plus aria-hidden="true" />
					</Button>
				}
			/>
			{pageRefreshFailed ? (
				<RefreshError
					subject={`this ${noun}`}
					retrying={pageRefreshing}
					onRetry={() => void refresh()}
				/>
			) : (
				!empty &&
				!manual &&
				sorted.data &&
				sorted.isError && (
					<RefreshError
						subject={items}
						retrying={sorted.isFetching}
						onRetry={() => void sorted.refetch()}
					/>
				)
			)}
			{!empty && (
				<CollectionSortControls
					sort={sort}
					disabled={reorder.isPending}
					onChange={(next) => {
						setSort(next);
						setReorderMode(false);
						resetReorderFeedback();
					}}
				>
					<CollectionTrackFilter
						query={query}
						disabled={reorder.isPending}
						onChange={(next) => {
							setQuery(next);
							setReorderMode(false);
							resetReorderFeedback();
						}}
					/>
					{canReorder && (
						<Button
							variant={reordering ? "default" : "outline"}
							disabled={reorder.isPending}
							onClick={() => {
								setReorderMode(!reordering);
								resetReorderFeedback();
							}}
						>
							{reordering ? (
								<Check data-icon="inline-start" aria-hidden="true" />
							) : (
								<ArrowUpDown data-icon="inline-start" aria-hidden="true" />
							)}
							{reordering ? "Done" : "Reorder"}
						</Button>
					)}
				</CollectionSortControls>
			)}
			{empty ? (
				<div className="rounded-xl border border-dashed px-4 py-8 text-center">
					<p className="text-sm font-medium">
						No {items} in this {noun}
					</p>
					<p className="mt-1 text-sm text-muted-foreground">
						Add tracks from your library to listen to them here.
					</p>
				</div>
			) : !manual && sortedTracks.length === 0 ? (
				sorted.isError ? (
					<div className="flex flex-wrap items-center gap-3">
						<p role="alert" className="text-sm text-destructive">
							Could not sort {items}. {sorted.error.message}
						</p>
						<Button variant="outline" onClick={() => void sorted.refetch()}>
							Try again
						</Button>
					</div>
				) : (
					<output className="block py-4 text-sm text-muted-foreground">
						Sorting {items}...
					</output>
				)
			) : visible.length === 0 ? (
				loadingFilter ? (
					<output className="block py-4 text-sm text-muted-foreground">
						Loading {items} to filter...
					</output>
				) : (
					<div className="rounded-xl border border-dashed px-4 py-8 text-center">
						<p className="text-sm font-medium">No {items} match this filter</p>
						<Button
							variant="outline"
							className="mt-3"
							onClick={() => {
								setQuery("");
								resetReorderFeedback();
							}}
						>
							Clear filter
						</Button>
					</div>
				)
			) : (
				<>
					<output className="block text-sm break-words text-muted-foreground">
						{reorder.isPending
							? "Saving order..."
							: loadingAll
								? `Loading ${items} to reorder...`
								: loadingFilter
									? `Loading ${items} to filter...`
									: (moved ??
										(reordering
											? `Use the arrows to arrange ${items}. Each move is saved.`
											: describeSort(sort)))}
						{!manual && ` Switch to manual order to reorder ${items}.`}
						{filtered && ` Showing ${items} that match this filter.`}
					</output>
					{reorder.isError && (
						<p role="alert" className="text-sm text-destructive">
							{isApiError(reorder.error) && reorder.error.code === "CONFLICT"
								? `Could not save the order because the ${items} in this ${noun} changed. Please try again.`
								: `Could not save the order. ${reorder.error.message}`}
						</p>
					)}
					<InfiniteScroll
						next={
							pageQuery
								? nextPageQuery(pageQuery)
								: {
										hasPage: false,
										isLoading: false,
										isError: false,
										load: async () => undefined,
									}
						}
					>
						<ul
							ref={listRef}
							aria-busy={reorder.isPending || loadingAll || loadingFilter}
							className="space-y-2 sm:space-y-1"
						>
							{visible.map((track, index) => (
								<TrackRow
									key={track.id}
									track={track}
									detail={sortedValue(sort, track)}
								>
									{reordering ? (
										<CollectionReorderButtons
											trackId={track.id}
											title={track.title}
											index={index}
											count={memberCount}
											busy={reorder.isPending || loadingAll}
											onMove={(offset) => move(index, offset)}
										/>
									) : (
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
													resetReorderFeedback();
													setRemoving(track);
												}}
											>
												<CircleMinus className="size-4" />
											</Button>
										</div>
									)}
								</TrackRow>
							))}
						</ul>
					</InfiniteScroll>
				</>
			)}
			{adding && (
				<AddCollectionTracksDialog
					collection={collection}
					onClose={(added) => {
						setAdding(false);
						if (added > 0) {
							toastManager.add({
								title: `Added ${countItems(collection.type, added)} to "${collection.name}".`,
							});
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
						toastManager.add({
							title: `Removed "${removing.title}" from "${collection.name}".`,
						});
					}}
				/>
			)}
		</section>
	);
}
