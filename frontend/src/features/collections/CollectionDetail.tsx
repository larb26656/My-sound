import type { ReactNode } from "react";
import { SectionHeader } from "#/components/SectionHeader";
import { Badge } from "#/components/ui/badge";
import type { Collection } from "#/lib/api/collections";
import { CollectionArt } from "./CollectionArt";
import { CollectionDetailSkeleton } from "./CollectionDetail.Skeleton";
import { collectionTypeInfo } from "./collection-types";

export function CollectionDetail({
	collection,
	actions,
	children,
}: {
	collection: Collection;
	actions?: ReactNode;
	children?: ReactNode;
}) {
	const { label, noun, Icon } = collectionTypeInfo[collection.type];

	return (
		<div className="mx-auto max-w-md space-y-8">
			<header className="flex flex-col items-center text-center">
				<CollectionArt
					collection={collection}
					className="aspect-square w-52 rounded-[1.75rem] shadow-xl sm:w-60"
				/>
				<Badge variant="secondary" className="mt-5">
					<Icon data-icon="inline-start" aria-hidden="true" />
					{label}
				</Badge>
				<h2 className="mt-2 max-w-full text-2xl font-bold break-words">
					{collection.name}
				</h2>
				{actions}
			</header>
			{collection.description && (
				<section aria-labelledby="collection-about-heading">
					<SectionHeader
						variant="subsection"
						id="collection-about-heading"
						title={`About this ${noun}`}
					/>
					<p className="mt-2 text-sm break-words whitespace-pre-wrap text-muted-foreground">
						{collection.description}
					</p>
				</section>
			)}
			{children}
		</div>
	);
}

CollectionDetail.Skeleton = CollectionDetailSkeleton;
