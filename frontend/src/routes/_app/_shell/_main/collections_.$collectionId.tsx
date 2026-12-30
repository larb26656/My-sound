import { createFileRoute } from "@tanstack/react-router";
import { CollectionPage } from "#/features/collections/CollectionPage";

export const Route = createFileRoute(
	"/_app/_shell/_main/collections_/$collectionId",
)({
	component: CollectionRoute,
});

function CollectionRoute() {
	const { collectionId } = Route.useParams();
	return <CollectionPage key={collectionId} collectionId={collectionId} />;
}
