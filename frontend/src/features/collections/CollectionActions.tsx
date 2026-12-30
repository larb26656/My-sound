import { Image, MoreHorizontal, Pencil, Trash2 } from "lucide-react";
import { useState } from "react";
import { EditCoverDialog } from "#/components/EditCoverDialog";
import { AppBarButton } from "#/components/layout/AppBar";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import type { CollectionDetail } from "#/lib/api/collections";
import { collectionTypeInfo } from "./collection-types";
import { DeleteCollectionDialog } from "./DeleteCollectionDialog";
import { EditCollectionDialog } from "./EditCollectionDialog";

export function CollectionActions({
	collection,
	onNotice = () => {},
}: {
	collection: CollectionDetail;
	onNotice?: (message: string | undefined) => void;
}) {
	const { label, noun } = collectionTypeInfo[collection.type];
	const [dialog, setDialog] = useState<"edit" | "cover" | "delete">();

	function open(next: "edit" | "cover" | "delete") {
		onNotice(undefined);
		setDialog(next);
	}
	const close = () => setDialog(undefined);

	return (
		<>
			<DropdownMenu>
				<DropdownMenuTrigger
					render={<AppBarButton aria-label="Collection options" />}
				>
					<MoreHorizontal />
				</DropdownMenuTrigger>
				<DropdownMenuContent align="end">
					<DropdownMenuItem onClick={() => open("edit")}>
						<Pencil />
						Edit {noun}
					</DropdownMenuItem>
					<DropdownMenuItem onClick={() => open("cover")}>
						<Image />
						Edit cover
					</DropdownMenuItem>
					<DropdownMenuItem
						variant="destructive"
						onClick={() => open("delete")}
					>
						<Trash2 />
						Delete {noun}
					</DropdownMenuItem>
				</DropdownMenuContent>
			</DropdownMenu>
			{dialog === "cover" && (
				<EditCoverDialog
					open
					onOpenChange={(next) => {
						if (!next) close();
					}}
					entity="collections"
					id={collection.id}
					url={collection.cover_url}
					onSaved={(change) => onNotice(`${label} cover ${change}.`)}
				/>
			)}
			{dialog === "delete" && (
				<DeleteCollectionDialog collection={collection} onClose={close} />
			)}
			{dialog === "edit" && (
				<EditCollectionDialog
					collection={collection}
					onClose={close}
					onSaved={(saved) => {
						close();
						onNotice(
							`${collectionTypeInfo[saved.type].label} "${saved.name}" updated.`,
						);
					}}
				/>
			)}
		</>
	);
}
