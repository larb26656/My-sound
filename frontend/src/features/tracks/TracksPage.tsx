import { Music2, Play } from "lucide-react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { AppBar } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { Button } from "#/components/ui/button";
import { useTracks } from "#/hooks/queries";
import { usePlayerStore } from "#/stores/player";

export function TracksPage() {
	const query = useTracks();
	const selectTrack = usePlayerStore((state) => state.selectTrack);
	const tracks = query.data?.pages.flatMap((page) => page.tracks) ?? [];

	return (
		<>
			<AppBar title="Tracks" left={<AppMenuButton />} />
			<section className="mx-auto max-w-3xl space-y-6 p-5 sm:px-8 md:py-12">
				<div className="flex items-center gap-5 py-5 sm:gap-7">
					<div className="grid size-28 shrink-0 place-items-center rounded-2xl bg-[#171b27] text-white shadow-xl shadow-black/15 sm:size-36">
						<Music2 className="size-10" strokeWidth={1.2} aria-hidden="true" />
					</div>
					<div>
						<p className="text-sm text-muted-foreground">
							Your music collection
						</p>
						<h1 className="mt-1 text-3xl font-bold tracking-tight">Tracks</h1>
						<p className="mt-2 text-sm text-muted-foreground">
							{tracks.length} {tracks.length === 1 ? "track" : "tracks"}
						</p>
					</div>
				</div>
				{query.isPending ? (
					<output className="block text-sm text-muted-foreground">
						Loading tracks...
					</output>
				) : query.isError && !query.data ? (
					<ErrorState
						error={query.error}
						title="Could not load tracks"
						message="We could not load your tracks."
						action={
							<Button variant="outline" onClick={() => void query.refetch()}>
								Try again
							</Button>
						}
					/>
				) : tracks.length === 0 ? (
					<EmptyState
						title="No tracks yet"
						description="Tracks will appear here when they are available."
					/>
				) : (
					<>
						<ul className="space-y-1">
							{tracks.map((track, index) => (
								<li
									key={track.id ?? `missing-id-${index}`}
									className="flex min-h-16 items-center gap-4 rounded-xl px-1 transition-colors hover:bg-muted"
								>
									<span className="w-7 shrink-0 text-sm tabular-nums text-muted-foreground">
										{String(index + 1).padStart(2, "0")}
									</span>
									<div className="min-w-0 flex-1">
										<p className="truncate text-sm font-semibold">
											{track.title || "Untitled track"}
										</p>
										<p className="mt-1 truncate text-sm text-muted-foreground">
											{track.artist || "Unknown artist"}
										</p>
									</div>
									<Button
										variant="ghost"
										size="icon"
										aria-label={`Play ${track.title || "track"}`}
										disabled={!track.id}
										onClick={() => void selectTrack(track)}
									>
										<Play className="size-4" fill="currentColor" />
									</Button>
								</li>
							))}
						</ul>
						{query.isFetchNextPageError && (
							<p role="alert" className="text-sm text-destructive">
								Could not load more tracks. Please try again.
							</p>
						)}
						{query.hasNextPage && (
							<Button
								variant="outline"
								disabled={query.isFetchingNextPage}
								onClick={() => void query.fetchNextPage()}
							>
								{query.isFetchingNextPage ? "Loading..." : "Load more"}
							</Button>
						)}
					</>
				)}
			</section>
		</>
	);
}
