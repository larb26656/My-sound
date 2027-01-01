import { zodResolver } from "@hookform/resolvers/zod";
import type { UseMutationResult } from "@tanstack/react-query";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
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
	FieldDescription,
	FieldError,
	FieldGroup,
	FieldLabel,
} from "#/components/ui/field";
import { Input } from "#/components/ui/input";
import { isApiError } from "#/lib/api";
import { removeCover, uploadCover } from "#/lib/api/covers";
import type { RadioStation } from "#/lib/api/radio";
import { radioStationKeys } from "#/lib/query-keys";

// The URL parser repairs forms such as "http:live" and "https:///live", so
// require an explicit scheme and host before parsing.
function isStreamUrl(value: string) {
	if (!/^https?:\/\/[^/?#\\]/i.test(value) || /\s/.test(value)) return false;
	try {
		return new URL(value).hostname !== "";
	} catch {
		return false;
	}
}

const radioStationSchema = z.object({
	name: z.string().trim().min(1, "Please enter a station name"),
	stream_url: z
		.string()
		.trim()
		.min(1, "Please enter a stream URL")
		.refine(
			(value) => value === "" || isStreamUrl(value),
			"Enter a valid HTTP or HTTPS URL",
		),
});

export type RadioStationFormValues = z.infer<typeof radioStationSchema>;

/**
 * The form shared by creating and editing a station. It closes after
 * `mutation` succeeds and resets `mutation` whenever it closes. Keep `initialValues`
 * stable while the dialog is open; a new object discards the user's input.
 */
export function RadioStationFormDialog({
	open,
	title,
	submitLabel,
	pendingLabel,
	initialValues,
	mutation,
	onClose,
	allowCover = false,
	station,
}: {
	open: boolean;
	title: string;
	submitLabel: string;
	pendingLabel: string;
	initialValues: RadioStationFormValues;
	mutation: Pick<
		UseMutationResult<RadioStation, Error, RadioStationFormValues>,
		"isPending" | "error" | "mutate" | "reset"
	>;
	onClose: () => void;
	allowCover?: boolean;
	station?: RadioStation;
}) {
	const { isPending, error } = mutation;
	const client = useQueryClient();
	const [cover, setCover] = useState<File>();
	const [removed, setRemoved] = useState(false);
	const savedValues = useRef(initialValues);
	const [created, setCreated] = useState<RadioStation>();
	const [uploading, setUploading] = useState(false);
	const [uploadError, setUploadError] = useState<string>();
	const pending = isPending || uploading;
	async function finish(savedStation: RadioStation) {
		if (!cover && !removed) {
			close();
			return;
		}
		setUploading(true);
		setUploadError(undefined);
		try {
			if (cover) await uploadCover("radio-stations", savedStation.id, cover);
			else if (removed) await removeCover("radio-stations", savedStation.id);
			await client.invalidateQueries({ queryKey: radioStationKeys.lists() });
			close();
		} catch {
			setCreated(savedStation);
			setUploadError(
				station
					? "Station details were saved, but its cover could not be updated. Try again."
					: "Station created, but its cover could not be uploaded. Try again or close and edit its cover later.",
			);
		} finally {
			setUploading(false);
		}
	}
	const form = useForm<RadioStationFormValues>({
		resolver: zodResolver(radioStationSchema),
		defaultValues: initialValues,
	});

	useEffect(() => {
		if (open) {
			form.reset(initialValues);
			setCover(undefined);
			setCreated(undefined);
			setRemoved(false);
			savedValues.current = initialValues;
			setUploadError(undefined);
		}
	}, [open, initialValues, form.reset]);

	function close() {
		mutation.reset();
		onClose();
	}

	return (
		<Dialog
			open={open}
			onOpenChange={(nextOpen) => {
				if (!nextOpen && !pending) close();
			}}
		>
			<DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto">
				<DialogHeader>
					<DialogTitle>{title}</DialogTitle>
				</DialogHeader>
				<form
					onSubmit={form.handleSubmit((values) => {
						const existing = created ?? station;
						if (
							existing &&
							JSON.stringify(values) === JSON.stringify(savedValues.current)
						)
							void finish(existing);
						else
							mutation.mutate(values, {
								onSuccess: (saved) => {
									savedValues.current = values;
									void finish(saved);
								},
							});
					})}
					noValidate
					className="space-y-4"
				>
					<FieldGroup>
						{(allowCover || station) && (
							<CoverPicker
								file={cover}
								imageURL={removed ? undefined : station?.cover_url}
								onChange={(file) => {
									setCover(file);
									setRemoved(false);
								}}
								onRemove={() => {
									setCover(undefined);
									setRemoved(!!station?.cover_url);
								}}
								disabled={pending}
							/>
						)}
						<Controller
							name="name"
							control={form.control}
							render={({ field, fieldState }) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="radio-station-name">Name</FieldLabel>
									<Input
										{...field}
										id="radio-station-name"
										disabled={pending || (!!created && !station)}
										autoFocus
										aria-invalid={fieldState.invalid}
										aria-describedby={
											fieldState.invalid
												? "radio-station-name-error"
												: undefined
										}
									/>
									{fieldState.invalid && (
										<FieldError
											id="radio-station-name-error"
											errors={[fieldState.error]}
										/>
									)}
								</Field>
							)}
						/>
						<Controller
							name="stream_url"
							control={form.control}
							render={({ field, fieldState }) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="radio-station-url">
										Stream URL
									</FieldLabel>
									<Input
										{...field}
										id="radio-station-url"
										disabled={pending || (!!created && !station)}
										type="url"
										inputMode="url"
										autoCapitalize="none"
										autoCorrect="off"
										spellCheck={false}
										placeholder="https://example.com/stream"
										aria-invalid={fieldState.invalid}
										aria-describedby={
											fieldState.invalid
												? "radio-station-url-hint radio-station-url-error"
												: "radio-station-url-hint"
										}
									/>
									<FieldDescription id="radio-station-url-hint">
										Use a direct link to the audio stream, starting with http://
										or https://.
									</FieldDescription>
									{fieldState.invalid && (
										<FieldError
											id="radio-station-url-error"
											errors={[fieldState.error]}
										/>
									)}
								</Field>
							)}
						/>
					</FieldGroup>
					{uploadError && (
						<p role="alert" className="text-sm text-destructive">
							{uploadError}
						</p>
					)}
					{error && (
						<p role="alert" className="text-sm text-destructive">
							{isApiError(error)
								? error.message
								: "Could not save this radio station. Please try again."}
						</p>
					)}
					<DialogFooter>
						<Button
							type="button"
							variant="outline"
							disabled={pending}
							onClick={close}
						>
							Cancel
						</Button>
						<Button type="submit" disabled={pending}>
							{pending ? pendingLabel : submitLabel}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}
