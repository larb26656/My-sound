import { Image, Pencil, Trash2, X } from "lucide-react";
import { useState } from "react";
import { EditCoverDialog } from "#/components/EditCoverDialog";
import { Button } from "#/components/ui/button";
import type { CollectionDetail } from "#/lib/api/collections";
import { collectionTypeInfo } from "./collection-types";
import { DeleteCollectionDialog } from "./DeleteCollectionDialog";
import { EditCollectionDialog } from "./EditCollectionDialog";

export function CollectionActions({
	collection,
}: {
	collection: CollectionDetail;
}) {
	const { label, noun } = collectionTypeInfo[collection.type];
	const [dialog, setDialog] = useState<"edit" | "cover" | "delete">();
	const [confirmation, setConfirmation] = useState<string>();

	function open(next: "edit" | "cover" | "delete") {
		setConfirmation(undefined);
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
			{confirmation && (
				<div className="flex items-center justify-between gap-3 rounded-xl bg-muted py-2 pr-2 pl-4">
					<output className="min-w-0 text-sm break-words">
						{confirmation}
					</output>
					<Button
						variant="ghost"
						size="icon-sm"
						aria-label="Dismiss"
						onClick={() => setConfirmation(undefined)}
					>
						<X />
					</Button>
				</div>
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
					onSaved={(change) => setConfirmation(`${label} cover ${change}.`)}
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
						setConfirmation(
							`${collectionTypeInfo[saved.type].label} "${saved.name}" updated.`,
						);
					}}
				/>
			)}
		</div>
	);
}
