import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import type { z } from "zod";
import { CoverPicker } from "#/components/CoverPicker";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import {
	Field,
	FieldError,
	FieldGroup,
	FieldLabel,
} from "#/components/ui/field";
import { Input } from "#/components/ui/input";
import { Textarea } from "#/components/ui/textarea";
import { useEditPlaylist } from "#/hooks/queries/usePlaylists";
import { removeCover, uploadCover } from "#/lib/api/covers";
import type { Playlist } from "#/lib/api/playlists";
import { playlistKeys } from "#/lib/query-keys";
import { playlistSchema } from "./CreatePlaylistDialog";

type Values = z.infer<typeof playlistSchema>;

export function EditPlaylistDialog({
	playlist,
	playlistId,
	open,
	onOpenChange,
}: {
	playlist: Playlist;
	playlistId: string;
	open: boolean;
	onOpenChange: (open: boolean) => void;
}) {
	const initial = {
		name: playlist.name ?? "",
		description: playlist.description ?? "",
	};
	const form = useForm<Values>({
		resolver: zodResolver(playlistSchema),
		defaultValues: initial,
	});
	const savedValues = useRef(initial);
	const [cover, setCover] = useState<File>();
	const [removed, setRemoved] = useState(false);
	const [pending, setPending] = useState(false);
	const [error, setError] = useState<string>();
	const edit = useEditPlaylist(playlistId);
	const client = useQueryClient();
	async function save(values: Values) {
		setPending(true);
		setError(undefined);
		let detailsSaved = false;
		try {
			if (
				values.name !== savedValues.current.name ||
				values.description !== savedValues.current.description
			) {
				await edit.mutateAsync(values);
				savedValues.current = values;
				detailsSaved = true;
			}
			if (cover) await uploadCover("playlists", playlistId, cover);
			else if (removed) await removeCover("playlists", playlistId);
			if (cover || removed)
				await client.invalidateQueries({ queryKey: playlistKeys.all });
			onOpenChange(false);
		} catch (caught) {
			const message =
				caught instanceof Error ? caught.message : "Please try again.";
			setError(
				detailsSaved
					? `Playlist details were saved, but the cover could not be updated. ${message}`
					: message,
			);
		} finally {
			setPending(false);
		}
	}

	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (!pending) onOpenChange(next);
			}}
		>
			<DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto">
				<DialogHeader>
					<DialogTitle>Edit playlist</DialogTitle>
				</DialogHeader>
				<form
					noValidate
					onSubmit={form.handleSubmit(save)}
					className="space-y-4"
				>
					<CoverPicker
						file={cover}
						imageURL={removed ? undefined : playlist.cover_url}
						disabled={pending}
						onChange={(file) => {
							setCover(file);
							setRemoved(false);
						}}
						onRemove={() => {
							setCover(undefined);
							setRemoved(!!playlist.cover_url);
						}}
					/>
					<FieldGroup>
						<Controller
							name="name"
							control={form.control}
							render={({ field, fieldState }) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="edit-playlist-name">Name</FieldLabel>
									<Input
										{...field}
										id="edit-playlist-name"
										disabled={pending}
										maxLength={200}
										aria-invalid={fieldState.invalid}
									/>
									{fieldState.invalid && (
										<FieldError errors={[fieldState.error]} />
									)}
								</Field>
							)}
						/>
						<Controller
							name="description"
							control={form.control}
							render={({ field, fieldState }) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="edit-playlist-description">
										Description (optional)
									</FieldLabel>
									<Textarea
										{...field}
										id="edit-playlist-description"
										disabled={pending}
										maxLength={1000}
										rows={3}
										aria-invalid={fieldState.invalid}
									/>
									{fieldState.invalid && (
										<FieldError errors={[fieldState.error]} />
									)}
								</Field>
							)}
						/>
					</FieldGroup>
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
							onClick={() => onOpenChange(false)}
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
