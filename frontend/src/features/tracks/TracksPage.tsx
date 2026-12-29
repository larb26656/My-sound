import { Music2 } from "lucide-react";
import { useState } from "react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { AppBar } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { Button } from "#/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "#/components/ui/card";
import { useTrackAudio, useTracks } from "#/hooks/queries";
import type { Track } from "#/lib/api/tracks";

export function TracksPage() {
	const query = useTracks();
	const audio = useTrackAudio();
	const [selected, setSelected] = useState<{ title: string; url: string }>();
	const [playbackError, setPlaybackError] = useState(false);
	const tracks = query.data?.pages.flatMap((page) => page.tracks) ?? [];

	async function selectTrack(track: Track) {
		if (!track.id) return;
		setSelected(undefined);
		setPlaybackError(false);
		try {
			const result = await audio.mutateAsync(track.id);
			if (!result.url) {
				setPlaybackError(true);
				return;
			}
			setSelected({ title: track.title || "Untitled track", url: result.url });
		} catch {
			setPlaybackError(true);
		}
	}

	return (
		<>
			<AppBar title="Tracks" left={<AppMenuButton />} />
			<section className="mx-auto max-w-3xl space-y-4 p-4 sm:px-6 md:py-7">
				<h1 className="sr-only">Tracks</h1>
				{selected && (
					<Card>
						<CardHeader>
							<CardTitle>Now playing: {selected.title}</CardTitle>
						</CardHeader>
						<CardContent>
							{/* biome-ignore lint/a11y/useMediaCaption: Audio tracks do not have caption files. */}
							<audio
								aria-label={`Audio player for ${selected.title}`}
								className="w-full"
								controls
								autoPlay
								src={selected.url}
								onError={() => setPlaybackError(true)}
							/>
						</CardContent>
					</Card>
				)}
				{playbackError && (
					<p role="alert" className="text-sm text-destructive">
						Could not play this track. Please try again.
					</p>
				)}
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
						<ul className="space-y-3">
							{tracks.map((track, index) => (
								<li key={track.id ?? `missing-id-${index}`}>
									<Card>
										<CardContent className="flex items-center justify-between gap-4">
											<div className="min-w-0">
												<p className="flex items-center gap-2 font-medium">
													<Music2
														className="size-4 shrink-0"
														aria-hidden="true"
													/>
													<span className="truncate">
														{track.title || "Untitled track"}
													</span>
												</p>
												<p className="mt-1 text-sm text-muted-foreground">
													{track.artist || "Unknown artist"}
												</p>
											</div>
											<Button
												variant="outline"
												aria-label={`Play ${track.title || "track"}`}
												disabled={!track.id || audio.isPending}
												onClick={() => void selectTrack(track)}
											>
												Play
												<span className="sr-only">
													{" "}
													{track.title || "track"}
												</span>
											</Button>
										</CardContent>
									</Card>
								</li>
							))}
						</ul>
						{audio.isPending && (
							<output className="block text-sm text-muted-foreground">
								Loading audio...
							</output>
						)}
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
