import { createFileRoute } from "@tanstack/react-router";
import { TracksPage } from "#/features/tracks/TracksPage";

export const Route = createFileRoute("/_app/_shell/_main/tracks")({
	component: TracksPage,
});
