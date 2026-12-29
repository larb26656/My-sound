import { createFileRoute } from "@tanstack/react-router";
import { PlaylistsPage } from "#/features/home/PlaylistsPage";

export const Route = createFileRoute("/_app/_shell/_main/playlists")({
	component: PlaylistsPage,
});
