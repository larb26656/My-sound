import type { CollectionType } from "#/lib/api/collections";
import { cn } from "#/lib/utils";
import { collectionTypeInfo } from "./collection-types";

export function CollectionArt({
	type,
	className,
}: {
	type: CollectionType;
	className?: string;
}) {
	const { Icon } = collectionTypeInfo[type];
	return (
		<span
			aria-hidden="true"
			className={cn(
				"grid shrink-0 place-items-center overflow-hidden bg-muted text-muted-foreground",
				className,
			)}
		>
			<Icon className="size-2/5" />
		</span>
	);
}
