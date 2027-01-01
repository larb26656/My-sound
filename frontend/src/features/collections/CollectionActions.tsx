import { Pencil, Trash2 } from "lucide-react";
import { useState } from "react";
import { AdaptiveMenu } from "#/components/AdaptiveMenu";
import { toastManager } from "#/components/ui/toaster";
import type { CollectionDetail } from "#/lib/api/collections";
import { collectionTypeInfo } from "./collection-types";
import { DeleteCollectionDialog } from "./DeleteCollectionDialog";
import { EditCollectionDialog } from "./EditCollectionDialog";

export function CollectionActions({
	collection,
}: {
	collection: CollectionDetail;
}) {
	const { noun } = collectionTypeInfo[collection.type];
	const [dialog, setDialog] = useState<"edit" | "delete">();

	function open(next: "edit" | "delete") {
		setDialog(next);
	}
	const close = () => setDialog(undefined);

	return (
		<>
			<AdaptiveMenu
				label="Collection options"
				title="Collection options"
				actions={[
					{ label: `Edit ${noun}`, icon: Pencil, onSelect: () => open("edit") },
					{
						label: `Delete ${noun}`,
						icon: Trash2,
						destructive: true,
						onSelect: () => open("delete"),
					},
				]}
			/>
			{dialog === "delete" && (
				<DeleteCollectionDialog collection={collection} onClose={close} />
			)}
			{dialog === "edit" && (
				<EditCollectionDialog
					collection={collection}
					onClose={close}
					onSaved={(saved) => {
						close();
						toastManager.add({
							title: `${collectionTypeInfo[saved.type].label} "${saved.name}" updated.`,
						});
					}}
				/>
			)}
		</>
	);
}
