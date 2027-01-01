import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { AlbumArt } from "#/components/AlbumArt";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { SectionHeader } from "#/components/SectionHeader";
import { Button, buttonVariants } from "#/components/ui/button";
import type { components } from "#/lib/api/schema";
import {
	MediaCard,
	mediaCardArtClassName,
	mediaCardClassName,
	mediaCardListClassName,
} from "./MediaCard";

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
					<Link
						to="/library"
						search={{ tab: "playlists" }}
						aria-label="View all playlists"
						className={buttonVariants({ variant: "ghost", size: "icon" })}
					>
						<ChevronRight />
					</Link>
				}
			/>
			{isPending ? (
				<div>
					<output className="sr-only">Loading playlists...</output>
					<div aria-hidden="true" className={mediaCardListClassName}>
						{["one", "two", "three", "four"].map((i) => (
							<MediaCard.Skeleton key={i} />
						))}
					</div>
				</div>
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
				<div className={mediaCardListClassName}>
					{playlists.map((playlist) => {
						const content = (
							<MediaCard
								key={playlist.id ?? playlist.name}
								art={
									<AlbumArt
										url={playlist.cover_url}
										className={mediaCardArtClassName}
									/>
								}
								title={playlist.name || "Untitled playlist"}
								subtitle="Playlist"
							/>
						);
						return playlist.id ? (
							<Link
								key={playlist.id}
								to="/playlist/$playlistId"
								params={{ playlistId: playlist.id }}
								className={mediaCardClassName}
							>
								{content}
							</Link>
						) : (
							<div key={playlist.name} className={mediaCardClassName}>
								{content}
							</div>
						);
					})}
				</div>
			)}
		</section>
	);
}
