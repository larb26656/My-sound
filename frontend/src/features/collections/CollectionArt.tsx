import { AlbumArt } from "#/components/AlbumArt";
import type { Collection } from "#/lib/api/collections";
import { collectionTypeInfo } from "./collection-types";

export function CollectionArt({
	collection,
	className,
}: {
	collection: Collection;
	className?: string;
}) {
	return (
		<AlbumArt
			url={collection.cover_url}
			fallbackIcon={collectionTypeInfo[collection.type].Icon}
			className={className}
		/>
	);
}
