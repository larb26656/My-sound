import { ChevronRight } from "lucide-react";
import { Link } from "@tanstack/react-router";
import { SectionHeader } from "#/components/SectionHeader";
import { Button, buttonVariants } from "#/components/ui/button";
import type { components } from "#/lib/api/schema";
import { PlaylistCard } from "./PlaylistCard";

type Playlist =
	components["schemas"]["internal_modules_playlist_adapter_http.playlistResponse"];

type PlaylistSectionProps = {
	playlists: Playlist[];
	isPending: boolean;
	isError: boolean;
	onCreate: () => void;
};

const artStyles = ["road", "cloud", "water", "moon", "wave", "glow", "dawn"];

export function PlaylistSection({
	playlists,
	isPending,
	isError,
	onCreate,
}: PlaylistSectionProps) {
	return (
		<section aria-labelledby="playlists-heading">
			<SectionHeader
				title="Your Playlists"
				id="playlists-heading"
				action={
					<div className="flex items-center gap-1">
						<Button size="sm" onClick={onCreate}>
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
				<p role="alert" className="text-sm text-destructive">
					Could not load playlists.
				</p>
			) : playlists.length === 0 ? (
				<div className="rounded-2xl border border-dashed p-6 text-center">
					<p className="text-sm text-muted-foreground">
						No playlists yet. Create one to start collecting tracks.
					</p>
				</div>
			) : (
				<ul className="space-y-2">
					{playlists.map((playlist, index) => (
						<PlaylistCard
							key={playlist.id ?? index}
							playlist={playlist}
							art={artStyles[index % artStyles.length]}
						/>
					))}
				</ul>
			)}
		</section>
	);
}
