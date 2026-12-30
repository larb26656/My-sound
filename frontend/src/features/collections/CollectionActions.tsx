import { Image, Pencil, Trash2 } from "lucide-react";
import { useState } from "react";
import { AdaptiveMenu } from "#/components/AdaptiveMenu";
import { EditCoverDialog } from "#/components/EditCoverDialog";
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
			<AdaptiveMenu
				label="Collection options"
				title="Collection options"
				dropdownOnly
				actions={[
					{ label: `Edit ${noun}`, icon: Pencil, onSelect: () => open("edit") },
					{ label: "Edit cover", icon: Image, onSelect: () => open("cover") },
					{
						label: `Delete ${noun}`,
						icon: Trash2,
						destructive: true,
						onSelect: () => open("delete"),
					},
				]}
			/>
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
