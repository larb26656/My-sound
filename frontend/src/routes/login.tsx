import { zodResolver } from "@hookform/resolvers/zod";
import { createFileRoute, redirect, useNavigate } from "@tanstack/react-router";
import { LockKeyhole, UserRound } from "lucide-react";
import { useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";
import { Button } from "#/components/ui/button";
import {
	Field,
	FieldError,
	FieldGroup,
	FieldLabel,
} from "#/components/ui/field";
import { Input } from "#/components/ui/input";
import { login, refreshSession } from "#/lib/auth/session";
import { getAccessToken, getRefreshToken } from "#/lib/auth/tokens";

export const Route = createFileRoute("/login")({
	beforeLoad: async () => {
		if (getAccessToken()) {
			throw redirect({ to: "/" });
		}
		if (getRefreshToken() && (await refreshSession())) {
			throw redirect({ to: "/" });
		}
	},
	component: LoginPage,
});

const loginSchema = z.object({
	username: z.string().trim().min(1, "Please enter a username"),
	password: z.string().min(1, "Please enter a password"),
});

type LoginForm = z.infer<typeof loginSchema>;

function LoginPage() {
	const navigate = useNavigate();
	const [submitError, setSubmitError] = useState<string | null>(null);
	const form = useForm<LoginForm>({
		resolver: zodResolver(loginSchema),
		defaultValues: { username: "", password: "" },
	});

	const submit = async (values: LoginForm) => {
		setSubmitError(null);
		try {
			await login(values.username, values.password);
			await navigate({ to: "/" });
		} catch (error) {
			setSubmitError(
				error instanceof Error ? error.message : "Could not sign in",
			);
		}
	};

	return (
		<main className="min-h-screen bg-[#050e27] text-white md:grid md:grid-cols-2">
			<div className="flex h-64 flex-col bg-[#050e27] px-4 pb-4 md:h-screen md:min-h-[620px] md:p-4">
				<div className="flex h-20 shrink-0 items-center gap-2 px-7 text-xl font-semibold tracking-tight md:absolute md:z-10 md:h-auto md:px-12 md:py-10 md:text-2xl">
					<img
						src="/images/my-sound-logo.svg"
						alt=""
						aria-hidden="true"
						className="size-7"
					/>{" "}
					My Sound
				</div>
				<img
					src="/images/login-glass.jpg"
					alt=""
					className="min-h-0 w-full flex-1 rounded-2xl object-cover object-center md:h-full"
				/>
			</div>
			<section className="flex items-center px-7 py-12 sm:px-12 md:min-h-screen md:px-14 lg:px-20">
				<div className="mx-auto w-full max-w-md space-y-10">
					<div className="space-y-3">
						<h1 className="text-4xl font-semibold tracking-tight sm:text-5xl">
							Sign in
						</h1>
						<p className="text-base text-white/85 sm:text-lg">
							Your music, right where you left it.
						</p>
					</div>
					<form onSubmit={form.handleSubmit(submit)} noValidate>
						<FieldGroup>
							<Controller
								name="username"
								control={form.control}
								render={({ field, fieldState }) => (
									<Field data-invalid={fieldState.invalid}>
										<FieldLabel htmlFor="username" className="sr-only">
											Username
										</FieldLabel>
										<div className="relative">
											<UserRound
												aria-hidden="true"
												className="pointer-events-none absolute left-0 top-1/2 size-5 -translate-y-1/2"
											/>
											<Input
												placeholder="Username"
												autoComplete="username"
												className="h-14 rounded-none border-0 border-b border-white bg-transparent pl-10 dark:bg-transparent text-base text-white shadow-none placeholder:text-white focus-visible:border-white focus-visible:ring-2 focus-visible:ring-white/50"
												{...field}
												id="username"
												aria-invalid={fieldState.invalid}
												aria-describedby={
													fieldState.invalid ? "username-error" : undefined
												}
											/>
										</div>
										{fieldState.invalid && (
											<FieldError
												id="username-error"
												errors={[fieldState.error]}
											/>
										)}
									</Field>
								)}
							/>
							<Controller
								name="password"
								control={form.control}
								render={({ field, fieldState }) => (
									<Field data-invalid={fieldState.invalid}>
										<FieldLabel htmlFor="password" className="sr-only">
											Password
										</FieldLabel>
										<div className="relative">
											<LockKeyhole
												aria-hidden="true"
												className="pointer-events-none absolute left-0 top-1/2 size-5 -translate-y-1/2"
											/>
											<Input
												placeholder="Password"
												autoComplete="current-password"
												className="h-14 rounded-none border-0 border-b border-white bg-transparent pl-10 dark:bg-transparent text-base text-white shadow-none placeholder:text-white focus-visible:border-white focus-visible:ring-2 focus-visible:ring-white/50"
												{...field}
												id="password"
												type="password"
												aria-invalid={fieldState.invalid}
												aria-describedby={
													fieldState.invalid ? "password-error" : undefined
												}
											/>
										</div>
										{fieldState.invalid && (
											<FieldError
												id="password-error"
												errors={[fieldState.error]}
											/>
										)}
									</Field>
								)}
							/>
							{submitError ? (
								<p className="text-sm text-destructive" role="alert">
									{submitError}
								</p>
							) : null}
							<Button
								type="submit"
								className="h-14 w-full rounded-full bg-white text-base font-semibold text-[#050e27] hover:bg-white/90"
								disabled={form.formState.isSubmitting}
							>
								{form.formState.isSubmitting ? "Signing in…" : "Sign in"}
							</Button>
						</FieldGroup>
					</form>
				</div>
			</section>
		</main>
	);
}
