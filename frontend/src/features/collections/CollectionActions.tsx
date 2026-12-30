import { Image, Pencil, Trash2 } from "lucide-react";
import { useState } from "react";
import { EditCoverDialog } from "#/components/EditCoverDialog";
import { Button } from "#/components/ui/button";
import type { CollectionDetail } from "#/lib/api/collections";
import { collectionTypeInfo } from "./collection-types";
import { DeleteCollectionDialog } from "./DeleteCollectionDialog";
import { EditCollectionDialog } from "./EditCollectionDialog";
import { SuccessNotice } from "./SuccessNotice";

export function CollectionActions({
	collection,
}: {
	collection: CollectionDetail;
}) {
	const { label, noun } = collectionTypeInfo[collection.type];
	const [dialog, setDialog] = useState<"edit" | "cover" | "delete">();
	const [successNotice, setSuccessNotice] = useState<string>();

	function open(next: "edit" | "cover" | "delete") {
		setSuccessNotice(undefined);
		setDialog(next);
	}
	const close = () => setDialog(undefined);

	return (
		<div className="mt-5 w-full space-y-4 text-left">
			<div className="flex flex-wrap justify-center gap-2">
				<Button variant="outline" onClick={() => open("edit")}>
					<Pencil data-icon="inline-start" aria-hidden="true" />
					Edit {noun}
				</Button>
				<Button variant="outline" onClick={() => open("cover")}>
					<Image data-icon="inline-start" aria-hidden="true" />
					Edit cover
				</Button>
				<Button variant="destructive" onClick={() => open("delete")}>
					<Trash2 data-icon="inline-start" aria-hidden="true" />
					Delete {noun}
				</Button>
			</div>
			{successNotice && (
				<SuccessNotice
					message={successNotice}
					onDismiss={() => setSuccessNotice(undefined)}
				/>
			)}
			{dialog === "cover" && (
				<EditCoverDialog
					open
					onOpenChange={(next) => {
						if (!next) close();
					}}
					entity="collections"
					id={collection.id}
					url={collection.cover_url}
					onSaved={(change) => setSuccessNotice(`${label} cover ${change}.`)}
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
						setSuccessNotice(
							`${collectionTypeInfo[saved.type].label} "${saved.name}" updated.`,
						);
					}}
				/>
			)}
		</div>
	);
}
