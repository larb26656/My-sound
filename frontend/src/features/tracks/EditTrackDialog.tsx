import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";
import { ImagePicker } from "#/components/ImagePicker";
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
import { removeCover, uploadCover } from "#/lib/api/covers";
import type { Track } from "#/lib/api/tracks";
import { playlistKeys, trackKeys } from "#/lib/query-keys";

const schema = z.object({
	title: z.string().trim().min(1, "Please enter a title"),
	artist: z.string().trim().min(1, "Please enter an artist"),
});
type Values = z.infer<typeof schema>;

export function EditTrackDialog({
	track,
	open,
	pending,
	error,
	onOpenChange,
	onSubmit,
}: {
	track?: Track;
	open: boolean;
	pending: boolean;
	error?: string;
	onOpenChange: (open: boolean) => void;
	onSubmit: (values: Values) => void;
}) {
	const form = useForm<Values>({
		resolver: zodResolver(schema),
		defaultValues: { title: "", artist: "" },
	});
	const client = useQueryClient();
	const [coverBusy, setCoverBusy] = useState(false);
	const [coverError, setCoverError] = useState<string>();
	const [coverURL, setCoverURL] = useState<string | null>();
	useEffect(() => {
		if (open) {
			form.reset({ title: track?.title ?? "", artist: track?.artist ?? "" });
			setCoverURL(track?.cover_url);
			setCoverError(undefined);
		}
	}, [open, track, form.reset]);
	async function updateCover(file?: File) {
		if (!track?.id) return;
		setCoverBusy(true);
		setCoverError(undefined);
		try {
			if (file) await uploadCover("tracks", track.id, file);
			else await removeCover("tracks", track.id);
			await Promise.all([
				client.invalidateQueries({ queryKey: trackKeys.all }),
				client.invalidateQueries({ queryKey: playlistKeys.all }),
			]);
			setCoverURL(file ? URL.createObjectURL(file) : null);
		} catch (caught) {
			setCoverError(
				caught instanceof Error ? caught.message : "Could not update cover",
			);
		} finally {
			setCoverBusy(false);
		}
	}
	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Edit track</DialogTitle>
					<DialogDescription>
						Update the track title and artist.
					</DialogDescription>
				</DialogHeader>
				<form
					noValidate
					onSubmit={form.handleSubmit(onSubmit)}
					className="space-y-4"
				>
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
										aria-invalid={fieldState.invalid}
									/>
									{fieldState.invalid && (
										<FieldError errors={[fieldState.error]} />
									)}
								</Field>
							)}
						/>
					</FieldGroup>
					<ImagePicker
						label="Cover image"
						imageURL={coverURL}
						disabled={coverBusy}
						onChange={(file) => void updateCover(file)}
					/>
					{coverURL && (
						<Button
							type="button"
							variant="outline"
							disabled={coverBusy}
							onClick={() => {
								if (window.confirm("Remove this cover?")) void updateCover();
							}}
						>
							Remove cover
						</Button>
					)}
					{coverError && (
						<p role="alert" className="text-sm text-destructive">
							{coverError}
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
