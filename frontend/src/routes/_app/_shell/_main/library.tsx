import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { LibraryPage } from "#/features/library/LibraryPage";

const searchSchema = z.object({
	tab: z
		.enum(["tracks", "playlists", "collections"])
		.catch("tracks")
		.default("tracks"),
});

export const Route = createFileRoute("/_app/_shell/_main/library")({
	validateSearch: searchSchema,
	component: LibraryPage,
});
