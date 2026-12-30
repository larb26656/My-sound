import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { SectionHeader } from "#/components/SectionHeader";
import { Button, buttonVariants } from "#/components/ui/button";
import type { components } from "#/lib/api/schema";
import { PlaylistRow } from "./PlaylistRow";

type Playlist =
	components["schemas"]["internal_modules_playlist_adapter_http.playlistResponse"];

type PlaylistSectionProps = {
	playlists: Playlist[];
	isPending: boolean;
	isError: boolean;
	onRetry: () => void;
	onCreate: () => void;
};

export function PlaylistSection({
	playlists,
	isPending,
	isError,
	onRetry,
	onCreate,
}: PlaylistSectionProps) {
	return (
		<section aria-labelledby="playlists-heading">
			<SectionHeader
				title="Your Playlists"
				id="playlists-heading"
				action={
					<div className="flex items-center gap-1">
						<Button
							size="sm"
							onClick={onCreate}
							className="hidden md:inline-flex"
						>
							Create playlist
						</Button>
						<Link
							to="/playlists"
							aria-label="View all playlists"
							className={buttonVariants({ variant: "ghost", size: "icon" })}
						>
							<ChevronRight />
						</Link>
					</div>
				}
			/>
			{isPending ? (
				<p className="text-sm text-muted-foreground">Loading playlists...</p>
			) : isError ? (
				<ErrorState
					size="compact"
					error="Could not load playlists."
					title="Could not load playlists"
					message="Please try again."
					action={
						<Button variant="outline" onClick={onRetry}>
							Try again
						</Button>
					}
				/>
			) : playlists.length === 0 ? (
				<EmptyState
					size="compact"
					title="No playlists yet"
					description="Create one to start collecting tracks."
					action={<Button onClick={onCreate}>Create playlist</Button>}
				/>
			) : (
				<ul className="space-y-2">
					{playlists.map((playlist, index) => (
						<PlaylistRow key={playlist.id ?? index} playlist={playlist} />
					))}
				</ul>
			)}
		</section>
	);
}
