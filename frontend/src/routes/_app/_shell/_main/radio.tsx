import { createFileRoute } from "@tanstack/react-router";
import { RadioPage } from "#/features/radio/RadioPage";

export const Route = createFileRoute("/_app/_shell/_main/radio")({
	component: RadioPage,
});
