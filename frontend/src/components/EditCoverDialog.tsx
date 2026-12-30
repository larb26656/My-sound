import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { AlbumArt } from "#/components/AlbumArt";
import { ImagePicker } from "#/components/ImagePicker";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { type CoverOwner, removeCover, uploadCover } from "#/lib/api/covers";
import { collectionKeys, playlistKeys, trackKeys } from "#/lib/query-keys";

export function EditCoverDialog({
	open,
	onOpenChange,
	entity,
	id,
	url,
	hint,
	onSaved,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	entity: CoverOwner;
	id: string;
	/** The cover this entity owns. */
	url?: string | null;
	/** Explains what is shown while the entity has no cover. */
	hint?: string;
	onSaved?: (change: "updated" | "removed") => void;
}) {
	const client = useQueryClient();
	const [file, setFile] = useState<File>();
	const [removed, setRemoved] = useState(false);
	const [preview, setPreview] = useState<string>();
	const [busy, setBusy] = useState(false);
	const [error, setError] = useState<string>();

	useEffect(() => {
		if (open) {
			setFile(undefined);
			setRemoved(false);
			setError(undefined);
		}
	}, [open]);

	useEffect(() => {
		if (!file) {
			setPreview(undefined);
			return;
		}
		const objectURL = URL.createObjectURL(file);
		setPreview(objectURL);
		return () => URL.revokeObjectURL(objectURL);
	}, [file]);

	async function save() {
		setBusy(true);
		setError(undefined);
		try {
			if (file) await uploadCover(entity, id, file);
			else if (removed) await removeCover(entity, id);
			await Promise.all([
				client.invalidateQueries({ queryKey: playlistKeys.all }),
				client.invalidateQueries({ queryKey: trackKeys.all }),
				client.invalidateQueries({ queryKey: collectionKeys.all }),
			]);
			onOpenChange(false);
			onSaved?.(file ? "updated" : "removed");
		} catch (caught) {
			setError(
				caught instanceof Error ? caught.message : "Could not update cover",
			);
		} finally {
			setBusy(false);
		}
	}

	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (!busy) onOpenChange(next);
			}}
		>
			<DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto">
				<DialogHeader>
					<DialogTitle>Edit cover</DialogTitle>
				</DialogHeader>
				<div className="space-y-3">
					<AlbumArt
						url={removed ? undefined : preview || url}
						className="mx-auto size-44 rounded-2xl"
					/>
					{hint && !file && (
						<p className="text-center text-sm break-words text-muted-foreground">
							{hint}
						</p>
					)}
					<ImagePicker
						compact
						label="Cover image"
						disabled={busy}
						onChange={(selected) => {
							setFile(selected);
							setRemoved(false);
						}}
					/>
					{(file || (!removed && url)) && (
						<Button
							type="button"
							variant="secondary"
							className="w-full"
							disabled={busy}
							onClick={() => {
								setFile(undefined);
								setRemoved(true);
							}}
						>
							Remove cover
						</Button>
					)}
					{error && (
						<p role="alert" className="text-sm text-destructive">
							{error}
						</p>
					)}
				</div>
				<DialogFooter>
					<Button
						type="button"
						variant="outline"
						disabled={busy}
						onClick={() => onOpenChange(false)}
					>
						Cancel
					</Button>
					<Button
						type="button"
						disabled={busy || (!file && !removed)}
						onClick={() => void save()}
					>
						{busy ? "Saving..." : "Save"}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
