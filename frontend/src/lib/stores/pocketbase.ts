import { browser } from '$app/environment';
import { resolve } from '$app/paths';
import type { Permission } from '$lib/types/permission';
import PocketBase from 'pocketbase';
import { writable } from 'svelte/store';

// set backend url based on environment
export const backendUrl = import.meta.env.DEV ? 'http://127.0.0.1:8090/' : resolve('/');

// connect to backend
const pb = new PocketBase(backendUrl);
pb.autoCancellation(false);

const CF_RELOAD_GUARD_KEY = 'upsnap_cf_reauth_ts';

/**
 * Checks whether an upstream auth gateway (such as Cloudflare Access) is
 * intercepting API requests due to an expired session and reloads the page
 * (rate-limited) so the browser re-authenticates transparently.
 */
export async function checkAuthGatewayExpired(): Promise<boolean> {
	if (!browser) return false;
	try {
		const res = await fetch(`${backendUrl}api/health`, {
			method: 'GET',
			redirect: 'manual',
			cache: 'no-store'
		});
		if (res.type === 'opaqueredirect' || res.status === 401 || res.status === 403) {
			const lastReload = Number(sessionStorage.getItem(CF_RELOAD_GUARD_KEY) || '0');
			const now = Date.now();
			if (now - lastReload > 15000) {
				sessionStorage.setItem(CF_RELOAD_GUARD_KEY, String(now));
				window.location.reload();
			}
			return true;
		}
	} catch {
		// Network offline or blocked cross-origin redirect; ignore here.
	}
	return false;
}

// export stores
export const pocketbase = writable(pb);
export const permission = writable({} as Permission);
