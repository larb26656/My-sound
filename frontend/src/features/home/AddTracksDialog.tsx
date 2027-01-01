import { useMemo, useState } from "react";
import { ErrorState } from "#/components/ErrorState";
import { InfiniteScroll, nextPageQuery } from "#/components/InfiniteScroll";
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
import { TrackRow } from "#/features/tracks/TrackRow";
import { useTracks } from "#/hooks/queries";
import type { Track } from "#/lib/api/tracks";

export function AddTracksDialog({
	open,
	onOpenChange,
	existingTrackIds,
	onAdd,
	isAdding,
	error,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	existingTrackIds: string[];
	onAdd: (trackIds: string[]) => void;
	isAdding: boolean;
	error?: string;
}) {
	const query = useTracks(50);
	const [listRoot, setListRoot] = useState<HTMLDivElement | null>(null);
	const [search, setSearch] = useState("");
	const [selected, setSelected] = useState<string[]>([]);
	const existing = useMemo(() => new Set(existingTrackIds), [existingTrackIds]);
	const tracks: Track[] =
		query.data?.pages.flatMap((page) => page.tracks) ?? [];
	const available = tracks.filter(
		(track) => track.id && !existing.has(track.id),
	);
	const selectedAvailable = selected.filter((id) =>
		available.some((track) => track.id === id),
	);
	const filtered = available.filter((track) =>
		`${track.title ?? ""} ${track.artist ?? ""}`
			.toLocaleLowerCase()
			.includes(search.trim().toLocaleLowerCase()),
	);
	const toggle = (id: string) =>
		setSelected((current) =>
			current.includes(id)
				? current.filter((item) => item !== id)
				: [...current, id],
		);
	const close = (next: boolean) => {
		if (!next) {
			setSelected([]);
			setSearch("");
		}
		onOpenChange(next);
	};

	return (
		<Dialog open={open} onOpenChange={close}>
			<DialogContent className="sm:max-w-lg">
				<DialogHeader>
					<DialogTitle>Add tracks</DialogTitle>
					<DialogDescription>
						Select tracks to add to this playlist.
					</DialogDescription>
				</DialogHeader>
				<Input
					aria-label="Search tracks"
					placeholder="Search titles or artists"
					value={search}
					onChange={(event) => setSearch(event.target.value)}
				/>
				<div
					ref={setListRoot}
					className="max-h-72 overflow-y-auto rounded-lg border"
				>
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
							error={query.error}
							title="Could not load tracks"
							message="Please try again."
							action={
								<Button variant="outline" onClick={() => void query.refetch()}>
									Try again
								</Button>
							}
						/>
					) : (
						<InfiniteScroll root={listRoot} next={nextPageQuery(query)}>
							{available.length === 0 ? (
								<p className="p-4 text-sm text-muted-foreground">
									{query.hasNextPage
										? "No tracks available on this page."
										: tracks.length === 0
											? "No tracks available yet."
											: "All tracks are already in this playlist."}
								</p>
							) : filtered.length === 0 ? (
								<p className="p-4 text-sm text-muted-foreground">
									No tracks match your search.
								</p>
							) : (
								<ul className="divide-y">
									{filtered.map((track) => (
										<li key={track.id}>
											<label
												htmlFor={`track-${track.id}`}
												className="flex cursor-pointer items-center gap-3 p-3 hover:bg-muted/60"
											>
												<Checkbox
													id={`track-${track.id}`}
													checked={selected.includes(track.id ?? "")}
													onCheckedChange={() => track.id && toggle(track.id)}
												/>
												<span className="min-w-0 flex-1">
													<span className="block truncate text-sm font-medium">
														{track.title || "Untitled track"}
													</span>
													<span className="block truncate text-xs text-muted-foreground">
														{track.artist || "Unknown artist"}
													</span>
												</span>
											</label>
										</li>
									))}
								</ul>
							)}
						</InfiniteScroll>
					)}
				</div>
				{error && (
					<p role="alert" className="text-sm text-destructive">
						{error}
					</p>
				)}
				<DialogFooter>
					<Button
						type="button"
						variant="outline"
						disabled={isAdding}
						onClick={() => close(false)}
					>
						Cancel
					</Button>
					<Button
						type="button"
						disabled={isAdding || selectedAvailable.length === 0}
						onClick={() => onAdd(selectedAvailable)}
					>
						{isAdding
							? "Adding..."
							: `Add ${selectedAvailable.length || "tracks"}`}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
