import {
	Ellipsis,
	Heart,
	Library,
	Pause,
	Play,
	Search,
	Shuffle,
} from "lucide-react";

const recentSounds = [
	{ title: "Night Signals", artist: "Kairo", art: "moon" },
	{ title: "Drift", artist: "Mira", art: "wave" },
	{ title: "Afterglow", artist: "Lennox", art: "glow" },
	{ title: "Blue Hour", artist: "Mira", art: "dawn" },
];

const playlists = [
	{ title: "Late Night Drive", count: 12, art: "road" },
	{ title: "Quiet Mornings", count: 18, art: "cloud" },
	{ title: "Focus Flow", count: 24, art: "water" },
];

const playlistTracks = [
	{ title: "Neon Roads", artist: "Kairo", art: "wave" },
	{ title: "Through the Valley", artist: "Mira", art: "dawn" },
	{ title: "Window Light", artist: "Lennox", art: "glow" },
	{ title: "Still Awake", artist: "Kairo", art: "water" },
];

function Artwork({ art, className = "" }: { art: string; className?: string }) {
	return (
		<div
			aria-hidden="true"
			className={`home-art home-art-${art} ${className}`}
		/>
	);
}

export function HomePage() {
	return (
		<div className="mx-auto min-h-screen max-w-5xl bg-background pb-36 md:px-8">
			<header className="sticky top-0 z-10 flex h-16 items-center justify-between bg-background/90 px-5 backdrop-blur md:px-0">
				<span className="w-8" />
				<h1 className="text-2xl font-bold tracking-tight">my sound</h1>
				<button
					type="button"
					aria-label="Search sounds"
					className="rounded-full p-2 hover:bg-muted"
				>
					<Search className="size-6" />
				</button>
			</header>
			<main className="space-y-9 px-4 sm:px-6 md:px-0">
				<section aria-labelledby="recent-sounds-heading">
					<h2 id="recent-sounds-heading" className="mb-4 text-2xl font-bold">
						Recent Sounds
					</h2>
					<div className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-2 sm:-mx-6 sm:px-6 md:mx-0 md:px-0">
						{recentSounds.map((sound) => (
							<article
								key={sound.title}
								className="w-[clamp(8.5rem,34vw,10rem)] shrink-0"
							>
								<Artwork
									art={sound.art}
									className="aspect-square w-full rounded-2xl shadow-md"
								/>
								<h3 className="mt-2 truncate font-semibold">{sound.title}</h3>
								<p className="text-sm text-muted-foreground">{sound.artist}</p>
							</article>
						))}
					</div>
				</section>
				<section aria-labelledby="playlists-heading">
					<h2 id="playlists-heading" className="mb-3 text-2xl font-bold">
						Your Playlists
					</h2>
					<ul className="space-y-2">
						{playlists.map((playlist) => (
							<li
								key={playlist.title}
								className="flex min-h-24 items-center gap-4 rounded-2xl px-1"
							>
								<Artwork
									art={playlist.art}
									className="size-20 shrink-0 rounded-2xl"
								/>
								<div className="min-w-0 flex-1">
									<h3 className="truncate text-lg font-bold">
										{playlist.title}
									</h3>
									<p className="text-muted-foreground">
										{playlist.count} sounds
									</p>
								</div>
								<button
									type="button"
									aria-label={`More options for ${playlist.title}`}
									className="rounded-full p-2 text-muted-foreground hover:bg-muted"
								>
									<Ellipsis />
								</button>
							</li>
						))}
					</ul>
				</section>
				<section
					aria-labelledby="playlist-preview-heading"
					className="rounded-3xl bg-muted/50 p-4 sm:p-6"
				>
					<div className="mx-auto flex max-w-md flex-col items-center text-center">
						<Artwork
							art="road"
							className="aspect-square w-52 rounded-[1.75rem] shadow-xl sm:w-60"
						/>
						<h2
							id="playlist-preview-heading"
							className="mt-4 text-2xl font-bold"
						>
							Late Night Drive
						</h2>
						<p className="text-muted-foreground">12 sounds</p>
						<div className="mt-4 flex w-full gap-3">
							<button
								type="button"
								className="flex h-12 flex-1 items-center justify-center gap-2 rounded-full bg-primary font-semibold text-primary-foreground"
							>
								<Play className="size-5" fill="currentColor" />
								Play
							</button>
							<button
								type="button"
								className="flex h-12 flex-1 items-center justify-center gap-2 rounded-full bg-background font-semibold"
							>
								<Shuffle className="size-5" />
								Shuffle
							</button>
						</div>
						<ul className="mt-4 w-full divide-y divide-border/70 text-left">
							{playlistTracks.map((track) => (
								<li
									key={track.title}
									className="flex min-h-14 items-center gap-3 py-1"
								>
									<Artwork
										art={track.art}
										className="size-11 shrink-0 rounded-xl"
									/>
									<div className="min-w-0 flex-1">
										<p className="truncate font-semibold">{track.title}</p>
										<p className="text-sm text-muted-foreground">
											{track.artist}
										</p>
									</div>
									<button
										type="button"
										aria-label={`More options for ${track.title}`}
										className="rounded-full p-2 text-muted-foreground hover:bg-background"
									>
										<Ellipsis className="size-5" />
									</button>
								</li>
							))}
						</ul>
					</div>
				</section>
			</main>
			<div className="fixed inset-x-4 bottom-[calc(5.25rem+env(safe-area-inset-bottom,0px))] z-20 mx-auto flex max-w-3xl items-center gap-3 rounded-2xl border border-border/60 bg-card/90 p-3 shadow-lg backdrop-blur-xl md:bottom-4">
				<Artwork art="road" className="size-12 shrink-0 rounded-xl" />
				<div className="min-w-0 flex-1">
					<p className="truncate font-semibold">Neon Roads</p>
					<p className="text-sm text-muted-foreground">Kairo</p>
				</div>
				<button
					type="button"
					aria-label="Like Neon Roads"
					className="hidden rounded-full p-2 text-muted-foreground hover:bg-muted sm:block"
				>
					<Heart className="size-5" />
				</button>
				<button
					type="button"
					aria-label="Pause"
					className="grid size-11 place-items-center rounded-full bg-primary text-primary-foreground"
				>
					<Pause className="size-5" fill="currentColor" />
				</button>
				<button
					type="button"
					aria-label="Play next"
					className="rounded-full p-2 hover:bg-muted"
				>
					<Play className="size-5" fill="currentColor" />
				</button>
			</div>
			<nav
				aria-label="Main navigation"
				className="fixed inset-x-0 bottom-0 z-30 flex justify-around border-t border-border/60 bg-card/90 px-4 pt-2 pb-[calc(0.5rem+env(safe-area-inset-bottom,0px))] backdrop-blur-xl md:hidden"
			>
				<a
					href="/"
					aria-current="page"
					className="flex min-w-16 flex-col items-center gap-1 text-xs font-semibold"
				>
					<Play className="size-5" fill="currentColor" />
					Home
				</a>
				<button
					type="button"
					className="flex min-w-16 flex-col items-center gap-1 text-xs text-muted-foreground"
				>
					<Search className="size-5" />
					Search
				</button>
				<button
					type="button"
					className="flex min-w-16 flex-col items-center gap-1 text-xs text-muted-foreground"
				>
					<Library className="size-5" />
					Library
				</button>
			</nav>
		</div>
	);
}
