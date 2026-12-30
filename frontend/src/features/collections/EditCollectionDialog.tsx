import { zodResolver } from "@hookform/resolvers/zod";
import { useForm, useWatch } from "react-hook-form";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { useEditCollection } from "#/hooks/queries";
import type { Collection } from "#/lib/api/collections";
import {
	CollectionFields,
	type CollectionFormValues,
	collectionSchema,
	toCollectionInput,
} from "./CollectionFields";
import { collectionTypeInfo } from "./collection-types";

/** Mount to open; unmounting discards unsaved changes. */
export function EditCollectionDialog({
	collection,
	onClose,
	onSaved,
}: {
	collection: Collection;
	onClose: () => void;
	onSaved: (saved: Collection) => void;
}) {
	const edit = useEditCollection(collection.id);
	const form = useForm<CollectionFormValues>({
		resolver: zodResolver(collectionSchema),
		defaultValues: {
			type: collection.type,
			name: collection.name,
			description: collection.description ?? "",
		},
	});
	const type = useWatch({ control: form.control, name: "type" });
	const { noun, items } = collectionTypeInfo[collection.type];

	return (
		<Dialog
			open
			onOpenChange={(open) => {
				if (!open && !edit.isPending) onClose();
			}}
		>
			<DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto">
				<DialogHeader>
					<DialogTitle>Edit {noun}</DialogTitle>
				</DialogHeader>
				<form
					onSubmit={form.handleSubmit((values) =>
						edit.mutate(toCollectionInput(values), { onSuccess: onSaved }),
					)}
					noValidate
					className="space-y-4"
				>
					<CollectionFields control={form.control} />
					{type !== collection.type && (
						<p className="text-sm text-muted-foreground">
							Changing the type keeps your {items} and their order.
						</p>
					)}
					{edit.isError && (
						<p role="alert" className="text-sm text-destructive">
							{edit.error.message}
						</p>
					)}
					<DialogFooter>
						<Button
							type="button"
							variant="outline"
							disabled={edit.isPending}
							onClick={onClose}
						>
							Cancel
						</Button>
						<Button type="submit" disabled={edit.isPending}>
							{edit.isPending ? "Saving..." : "Save changes"}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}
