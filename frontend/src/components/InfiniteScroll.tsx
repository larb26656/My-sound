import { useEffect, useRef } from "react";
import { Button } from "#/components/ui/button";

type NextPage = {
	hasPage: boolean;
	isLoading: boolean;
	isError: boolean;
	load: () => Promise<unknown>;
};

export function nextPageQuery(query: {
	hasNextPage: boolean;
	isFetchingNextPage: boolean;
	isFetchNextPageError: boolean;
	fetchNextPage: () => Promise<unknown>;
}): NextPage {
	return {
		hasPage: query.hasNextPage,
		isLoading: query.isFetchingNextPage,
		isError: query.isFetchNextPageError,
		load: () => query.fetchNextPage(),
	};
}

export function useInfiniteScroll({
	hasPage,
	isLoading,
	isError,
	load,
	root,
	rootMargin = "200px",
}: NextPage & { root?: Element | null; rootMargin?: string }) {
	const sentinelRef = useRef<HTMLDivElement>(null);
	const pending = useRef(false);
	useEffect(() => {
		const node = sentinelRef.current;
		if (
			!node ||
			root === null ||
			!hasPage ||
			isLoading ||
			isError ||
			typeof IntersectionObserver === "undefined"
		)
			return;
		let active = true;
		const observer = new IntersectionObserver(
			(entries) => {
				if (
					!active ||
					pending.current ||
					!entries.some((entry) => entry.isIntersecting)
				)
					return;
				pending.current = true;
				void load()
					.catch(() => {})
					.finally(() => {
						pending.current = false;
					});
			},
			{ root: root ?? null, rootMargin },
		);
		observer.observe(node);
		return () => {
			active = false;
			observer.disconnect();
		};
	}, [hasPage, isLoading, isError, load, root, rootMargin]);
	return sentinelRef;
}

export function InfiniteScroll({
	children,
	next,
	root,
	rootMargin,
	loading,
	error,
}: {
	children: React.ReactNode;
	next: NextPage;
	root?: Element | null;
	rootMargin?: string;
	loading?: React.ReactNode;
	error?: React.ReactNode;
}) {
	const sentinelRef = useInfiniteScroll({ ...next, root, rootMargin });
	const unsupported = typeof IntersectionObserver === "undefined";
	return (
		<>
			{children}
			<div ref={sentinelRef} className="h-px" aria-hidden="true" />
			{next.isLoading &&
				(loading ?? (
					<output className="block py-4 text-center text-sm text-muted-foreground">
						Loading more...
					</output>
				))}
			{next.isError &&
				(error ?? (
					<div className="py-3 text-center">
						<p role="alert" className="text-sm text-destructive">
							Could not load more. Please try again.
						</p>
						<Button
							variant="outline"
							className="mt-2"
							onClick={() => void next.load()}
						>
							Try again
						</Button>
					</div>
				))}
			{unsupported && next.hasPage && !next.isLoading && !next.isError && (
				<div className="py-3 text-center">
					<Button variant="outline" onClick={() => void next.load()}>
						Load more
					</Button>
				</div>
			)}
		</>
	);
}
