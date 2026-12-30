import { createFileRoute } from "@tanstack/react-router";
import { CollectionsPage } from "#/features/collections/CollectionsPage";

export const Route = createFileRoute("/_app/_shell/_main/collections")({
	component: CollectionsPage,
});
