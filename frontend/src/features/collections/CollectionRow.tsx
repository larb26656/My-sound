import { Link } from "@tanstack/react-router";
import type { Collection } from "#/lib/api/collections";
import { CollectionArt } from "./CollectionArt";
import { CollectionRowSkeleton } from "./CollectionRow.Skeleton";
import { collectionTypeInfo } from "./collection-types";

export function CollectionRow({ collection }: { collection: Collection }) {
	return (
		<li className="min-w-0">
			<Link
				to="/collections/$collectionId"
				params={{ collectionId: collection.id }}
				className="flex min-h-14 items-center gap-3 p-1.5 rounded-xl transition-colors hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring sm:gap-4"
			>
				<CollectionArt
					collection={collection}
					className="size-11 rounded-[4px]"
				/>
				<div className="min-w-0 flex-1">
					<h2 className="truncate text-sm font-semibold">{collection.name}</h2>
					<p className="mt-1 text-sm text-muted-foreground">
						{collectionTypeInfo[collection.type].label}
					</p>
				</div>
			</Link>
		</li>
	);
}

CollectionRow.Skeleton = CollectionRowSkeleton;
