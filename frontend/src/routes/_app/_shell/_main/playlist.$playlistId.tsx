import { createFileRoute } from "@tanstack/react-router";
import { PlaylistPage } from "#/features/home/PlaylistPage";

export const Route = createFileRoute("/_app/_shell/_main/playlist/$playlistId")(
	{
		component: PlaylistRoute,
	},
);

function PlaylistRoute() {
	const { playlistId } = Route.useParams();
	return <PlaylistPage playlistId={playlistId} />;
}
