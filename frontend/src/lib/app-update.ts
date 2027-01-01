declare const __BUILD_VERSION__: string;

const attemptedVersionKey = "my-sound-update-attempt";
const checkInterval = 5 * 60 * 1000;

export function startUpdateChecks() {
	let checking = false;
	let attemptedVersion: string | null = null;
	try {
		attemptedVersion = sessionStorage.getItem(attemptedVersionKey);
	} catch {
		// Without storage, updates are skipped to prevent reload loops.
	}

	async function checkForUpdate() {
		if (checking || document.visibilityState !== "visible") return;
		checking = true;
		try {
			const response = await fetch(`/version.json?t=${Date.now()}`, {
				cache: "no-store",
			});
			if (!response.ok) return;
			const data: unknown = await response.json();
			if (
				!data ||
				typeof data !== "object" ||
				!("version" in data) ||
				typeof data.version !== "string" ||
				!data.version ||
				data.version === __BUILD_VERSION__ ||
				data.version === attemptedVersion
			)
				return;
			attemptedVersion = data.version;
			try {
				sessionStorage.setItem(attemptedVersionKey, data.version);
			} catch {
				// Do not reload if a reload loop cannot be prevented.
				return;
			}
			window.location.reload();
		} catch {
			// Retry at the next check when offline or the server is unavailable.
		} finally {
			checking = false;
		}
	}

	void checkForUpdate();
	document.addEventListener("visibilitychange", checkForUpdate);
	window.addEventListener("online", checkForUpdate);
	window.setInterval(checkForUpdate, checkInterval);
}
