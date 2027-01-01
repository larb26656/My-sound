import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";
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
import type { CreatePlaylistInput } from "#/lib/api/playlists";

export const playlistSchema = z.object({
	name: z
		.string()
		.trim()
		.min(1, "Please enter a playlist name")
		.max(200, "Names are limited to 200 characters"),
	description: z
		.string()
		.trim()
		.max(1000, "Descriptions are limited to 1000 characters"),
});

type PlaylistFormValues = z.infer<typeof playlistSchema>;

export function CreatePlaylistDialog({
	open,
	onOpenChange,
	onSubmit,
	isSubmitting,
	error,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	onSubmit: (values: CreatePlaylistInput, cover?: File) => void;
	isSubmitting: boolean;
	error?: string;
}) {
	const form = useForm<PlaylistFormValues>({
		resolver: zodResolver(playlistSchema),
		defaultValues: { name: "", description: "" },
	});
	const [cover, setCover] = useState<File>();

	useEffect(() => {
		if (open) {
			form.reset({ name: "", description: "" });
			setCover(undefined);
		}
	}, [open, form.reset]);

	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Create playlist</DialogTitle>
				</DialogHeader>
				<form
					onSubmit={form.handleSubmit((values) => onSubmit(values, cover))}
					noValidate
					className="space-y-4"
				>
					<CoverPicker
						file={cover}
						onChange={setCover}
						onRemove={() => setCover(undefined)}
						disabled={isSubmitting}
					/>
					<FieldGroup>
						<Controller
							name="name"
							control={form.control}
							render={({ field, fieldState }) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="playlist-name">Name</FieldLabel>
									<Input
										{...field}
										id="playlist-name"
										autoFocus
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
									<FieldLabel htmlFor="playlist-description">
										Description (optional)
									</FieldLabel>
									<Textarea
										{...field}
										id="playlist-description"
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
							disabled={isSubmitting}
							onClick={() => onOpenChange(false)}
						>
							Cancel
						</Button>
						<Button type="submit" disabled={isSubmitting}>
							{isSubmitting ? "Creating..." : "Create playlist"}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}
