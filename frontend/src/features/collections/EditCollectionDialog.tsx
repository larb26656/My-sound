import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { CoverPicker } from "#/components/CoverPicker";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { invalidateLibrary, useEditCollection } from "#/hooks/queries";
import type { Collection } from "#/lib/api/collections";
import { removeCover, uploadCover } from "#/lib/api/covers";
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
	const [cover, setCover] = useState<File>();
	const [removed, setRemoved] = useState(false);
	const [pending, setPending] = useState(false);
	const [error, setError] = useState<string>();
	const savedValues = useRef(
		JSON.stringify(
			toCollectionInput({
				type: collection.type,
				name: collection.name,
				description: collection.description ?? "",
			}),
		),
	);
	const savedCollection = useRef(collection);
	const client = useQueryClient();
	async function save(values: CollectionFormValues) {
		setPending(true);
		setError(undefined);
		let detailsSaved = false;
		try {
			const input = toCollectionInput(values);
			if (JSON.stringify(input) !== savedValues.current) {
				savedCollection.current = await edit.mutateAsync(input);
				savedValues.current = JSON.stringify(input);
				detailsSaved = true;
			}
			if (cover) await uploadCover("collections", collection.id, cover);
			else if (removed) await removeCover("collections", collection.id);
			if (cover || removed) await invalidateLibrary(client);
			onSaved(savedCollection.current);
		} catch (caught) {
			const message =
				caught instanceof Error ? caught.message : "Please try again.";
			setError(
				detailsSaved
					? `Collection details were saved, but the cover could not be updated. ${message}`
					: message,
			);
		} finally {
			setPending(false);
		}
	}
	const type = useWatch({ control: form.control, name: "type" });
	const { noun, items } = collectionTypeInfo[collection.type];

	return (
		<Dialog
			open
			onOpenChange={(open) => {
				if (!open && !pending) onClose();
			}}
		>
			<DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto">
				<DialogHeader>
					<DialogTitle>Edit {noun}</DialogTitle>
				</DialogHeader>
				<form
					onSubmit={form.handleSubmit(save)}
					noValidate
					className="space-y-4"
				>
					<CoverPicker
						file={cover}
						imageURL={removed ? undefined : collection.cover_url}
						disabled={pending}
						onChange={(file) => {
							setCover(file);
							setRemoved(false);
						}}
						onRemove={() => {
							setCover(undefined);
							setRemoved(!!collection.cover_url);
						}}
					/>
					<fieldset disabled={pending}>
						<CollectionFields control={form.control} />
					</fieldset>
					{type !== collection.type && (
						<p className="text-sm text-muted-foreground">
							Changing the type keeps your {items} and their order.
						</p>
					)}
					{error && (
						<p role="alert" className="text-sm text-destructive">
							{error}
						</p>
					)}
					<DialogFooter>
						<Button
							type="button"
							variant="outline"
							disabled={pending}
							onClick={onClose}
						>
							Cancel
						</Button>
						<Button type="submit" disabled={pending}>
							{pending ? "Saving..." : "Save changes"}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}
