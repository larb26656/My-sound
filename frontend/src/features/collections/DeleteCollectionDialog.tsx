import { useNavigate } from "@tanstack/react-router";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { toastManager } from "#/components/ui/toaster";
import { useDeleteCollection } from "#/hooks/queries";
import type { CollectionDetail } from "#/lib/api/collections";
import { collectionTypeInfo } from "./collection-types";

/** Confirms deletion, then returns to the Collections list. */
export function DeleteCollectionDialog({
	collection,
	onClose,
}: {
	collection: CollectionDetail;
	onClose: () => void;
}) {
	const { label, noun, items } = collectionTypeInfo[collection.type];
	const navigate = useNavigate();
	const deletion = useDeleteCollection(collection.id, () => {
		toastManager.add({ title: `${label} "${collection.name}" deleted.` });
		return navigate({
			to: "/collections",
			replace: true,
		});
	});

	return (
		<Dialog
			open
			onOpenChange={(open) => {
				if (!open && !deletion.isPending) onClose();
			}}
		>
			<DialogContent>
				<DialogHeader>
					<DialogTitle className="break-words">
						{`Delete "${collection.name}"?`}
					</DialogTitle>
					<DialogDescription>
						{collection.tracks.length > 0
							? `This ${noun} will be deleted. Its ${items} stay in your library and in any playlists.`
							: `This ${noun} will be deleted.`}
					</DialogDescription>
				</DialogHeader>
				<DialogFooter>
					<Button
						variant="outline"
						disabled={deletion.isPending}
						onClick={onClose}
					>
						Cancel
					</Button>
					<Button
						variant="destructive"
						disabled={deletion.isPending}
						onClick={() =>
							deletion.mutate(undefined, {
								onError: (error) =>
									toastManager.add({
										type: "error",
										title: "Could not delete collection.",
										description: error.message,
									}),
							})
						}
					>
						{deletion.isPending ? "Deleting..." : `Delete ${noun}`}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
