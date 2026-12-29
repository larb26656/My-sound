import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import type { z } from "zod";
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
import type { Playlist } from "#/lib/api/playlists";
import { playlistSchema } from "./CreatePlaylistDialog";

type Values = z.infer<typeof playlistSchema>;

export function EditPlaylistDialog({
	playlist,
	open,
	onOpenChange,
	onSubmit,
	pending,
	error,
}: {
	playlist: Playlist;
	open: boolean;
	onOpenChange: (open: boolean) => void;
	onSubmit: (values: Values) => void;
	pending: boolean;
	error?: string;
}) {
	const form = useForm<Values>({
		resolver: zodResolver(playlistSchema),
		defaultValues: { name: "", description: "" },
	});
	useEffect(() => {
		if (open)
			form.reset({
				name: playlist.name ?? "",
				description: playlist.description ?? "",
			});
	}, [open, playlist.name, playlist.description, form.reset]);

	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Edit playlist</DialogTitle>
				</DialogHeader>
				<form
					noValidate
					onSubmit={form.handleSubmit(onSubmit)}
					className="space-y-4"
				>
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
