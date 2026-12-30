import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect } from "react";
import { useForm, useWatch } from "react-hook-form";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import type { CreateCollectionInput } from "#/lib/api/collections";
import {
	CollectionFields,
	type CollectionFormValues,
	collectionSchema,
	toCollectionInput,
} from "./CollectionFields";
import { collectionTypeInfo } from "./collection-types";

const emptyValues: CollectionFormValues = {
	type: "album",
	name: "",
	description: "",
};

export function CreateCollectionDialog({
	open,
	onOpenChange,
	onSubmit,
	isSubmitting,
	error,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	onSubmit: (values: CreateCollectionInput) => void;
	isSubmitting: boolean;
	error?: string;
}) {
	const form = useForm<CollectionFormValues>({
		resolver: zodResolver(collectionSchema),
		defaultValues: emptyValues,
	});
	const { noun } =
		collectionTypeInfo[useWatch({ control: form.control, name: "type" })];

	useEffect(() => {
		if (open) form.reset(emptyValues);
	}, [open, form.reset]);

	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (!isSubmitting) onOpenChange(next);
			}}
		>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>New {noun}</DialogTitle>
				</DialogHeader>
				<form
					onSubmit={form.handleSubmit((values) =>
						onSubmit(toCollectionInput(values)),
					)}
					noValidate
					className="space-y-4"
				>
					<CollectionFields control={form.control} />
					{error && (
						<p role="alert" className="text-sm text-destructive">
							{error}
						</p>
					)}
					<DialogFooter>
						<Button
							type="button"
							variant="outline"
							disabled={isSubmitting}
							onClick={() => onOpenChange(false)}
						>
							Cancel
						</Button>
						<Button type="submit" disabled={isSubmitting}>
							{isSubmitting ? "Creating..." : `Create ${noun}`}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}
