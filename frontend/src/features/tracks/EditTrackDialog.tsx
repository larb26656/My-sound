import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";
import { CoverPicker } from "#/components/CoverPicker";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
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
import { invalidateLibrary, useEditTrack } from "#/hooks/queries";
import { removeCover, uploadCover } from "#/lib/api/covers";
import type { Track } from "#/lib/api/tracks";

const schema = z.object({
	title: z.string().trim().min(1, "Please enter a title"),
	artist: z.string().trim().min(1, "Please enter an artist"),
});
type Values = z.infer<typeof schema>;

export function EditTrackDialog({
	track,
	onOpenChange,
}: {
	track: Track;
	onOpenChange: (open: boolean) => void;
}) {
	const initial = { title: track.title ?? "", artist: track.artist ?? "" };
	const form = useForm<Values>({
		resolver: zodResolver(schema),
		defaultValues: initial,
	});
	const saved = useRef(initial);
	const [cover, setCover] = useState<File>();
	const [removed, setRemoved] = useState(false);
	const [pending, setPending] = useState(false);
	const [error, setError] = useState<string>();
	const edit = useEditTrack();
	const client = useQueryClient();
	async function save(values: Values) {
		if (!track.id) return;
		setPending(true);
		setError(undefined);
		let detailsSaved = false;
		try {
			if (
				values.title !== saved.current.title ||
				values.artist !== saved.current.artist
			) {
				await edit.mutateAsync({ id: track.id, values });
				saved.current = values;
				detailsSaved = true;
			}
			if (cover) await uploadCover("tracks", track.id, cover);
			else if (removed) await removeCover("tracks", track.id);
			if (cover || removed) await invalidateLibrary(client);
			onOpenChange(false);
		} catch (caught) {
			const message =
				caught instanceof Error ? caught.message : "Please try again.";
			setError(
				detailsSaved
					? `Track details were saved, but the cover could not be updated. ${message}`
					: message,
			);
		} finally {
			setPending(false);
		}
	}
	const fallbackFrom = track.collection?.name;

	return (
		<Dialog
			open
			onOpenChange={(next) => {
				if (!pending) onOpenChange(next);
			}}
		>
			<DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto">
				<DialogHeader>
					<DialogTitle>Edit track</DialogTitle>
					<DialogDescription>
						Update the track cover, title and artist.
					</DialogDescription>
				</DialogHeader>
				<form
					noValidate
					onSubmit={form.handleSubmit(save)}
					className="space-y-4"
				>
					<CoverPicker
						file={cover}
						imageURL={removed ? undefined : track.cover_url}
						disabled={pending}
						onChange={(file) => {
							setCover(file);
							setRemoved(false);
						}}
						onRemove={() => {
							setCover(undefined);
							setRemoved(!!track.cover_url);
						}}
					/>
					{fallbackFrom && (!track.cover_url || removed) && !cover && (
						<p className="text-center text-sm text-muted-foreground">
							This track uses the cover of "{fallbackFrom}" when it has no cover
							of its own.
						</p>
					)}
					<FieldGroup>
						<Controller
							name="title"
							control={form.control}
							render={({ field, fieldState }) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="track-title">Title</FieldLabel>
									<Input
										{...field}
										id="track-title"
										disabled={pending}
										aria-invalid={fieldState.invalid}
									/>
									{fieldState.invalid && (
										<FieldError errors={[fieldState.error]} />
									)}
								</Field>
							)}
						/>
						<Controller
							name="artist"
							control={form.control}
							render={({ field, fieldState }) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="track-artist">Artist</FieldLabel>
									<Input
										{...field}
										id="track-artist"
										disabled={pending}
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
