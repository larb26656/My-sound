import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect, useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { ImagePicker } from "#/components/ImagePicker";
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
	isRetry,
	error,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	onSubmit: (values: CreateCollectionInput, cover?: File) => void;
	/** The Collection exists and only its cover is outstanding. */
	isRetry: boolean;
	isSubmitting: boolean;
	error?: string;
}) {
	const form = useForm<CollectionFormValues>({
		resolver: zodResolver(collectionSchema),
		defaultValues: emptyValues,
	});
	const { noun } =
		collectionTypeInfo[useWatch({ control: form.control, name: "type" })];

	const [cover, setCover] = useState<File>();

	useEffect(() => {
		if (open) {
			form.reset(emptyValues);
			setCover(undefined);
		}
	}, [open, form.reset]);

	const [idleLabel, busyLabel] = isRetry
		? ["Try again", "Saving..."]
		: [`Create ${noun}`, "Creating..."];
	const submitLabel = isSubmitting ? busyLabel : idleLabel;

	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (!isSubmitting) onOpenChange(next);
			}}
		>
			<DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto">
				<DialogHeader>
					<DialogTitle>New {noun}</DialogTitle>
				</DialogHeader>
				<form
					onSubmit={form.handleSubmit((values) =>
						onSubmit(toCollectionInput(values), cover),
					)}
					noValidate
					className="space-y-4"
				>
					<CollectionFields control={form.control} />
					<ImagePicker
						label="Cover image"
						file={cover}
						disabled={isSubmitting}
						onChange={setCover}
					/>
					{cover && (
						<Button
							type="button"
							variant="ghost"
							size="sm"
							disabled={isSubmitting}
							onClick={() => setCover(undefined)}
						>
							Remove cover image
						</Button>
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
							disabled={isSubmitting}
							onClick={() => onOpenChange(false)}
						>
							{isRetry ? "Close" : "Cancel"}
						</Button>
						<Button type="submit" disabled={isSubmitting}>
							{submitLabel}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}
