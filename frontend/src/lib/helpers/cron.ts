import { m } from '$lib/paraglide/messages';
import { dateFnsLocale } from '$lib/stores/locale';
import { backendUrl } from '$lib/stores/pocketbase';
import { CronExpressionParser } from 'cron-parser';
import { formatDate, type Locale } from 'date-fns';
import { get } from 'svelte/store';

const CRON_DESCRIPTORS: Record<string, string> = {
	'@yearly': '0 0 0 1 1 *',
	'@annually': '0 0 0 1 1 *',
	'@monthly': '0 0 0 1 * *',
	'@weekly': '0 0 0 * * 0',
	'@daily': '0 0 0 * * *',
	'@midnight': '0 0 0 * * *',
	'@hourly': '0 0 * * * *'
};

const DURATION_UNITS_MS: Record<string, number> = {
	ms: 1,
	s: 1000,
	m: 60 * 1000,
	h: 60 * 60 * 1000
};

function parseEveryDescriptorMs(expression: string): number | null {
	const match = expression.trim().match(/^@every\s+(.+)$/);
	if (!match) return null;
	const raw = match[1].trim();
	const tokenRe = /(\d+(?:\.\d+)?)(ms|s|m|h)/g;
	let totalMs = 0;
	let consumed = 0;
	for (const part of raw.matchAll(tokenRe)) {
		if (part.index !== consumed) return null;
		consumed += part[0].length;
		const value = Number(part[1]);
		const unit = DURATION_UNITS_MS[part[2]];
		if (!Number.isFinite(value) || !unit) return null;
		totalMs += value * unit;
	}
	if (consumed !== raw.length || totalMs <= 0) return null;
	return totalMs;
}

export function nextCronDate(expression: string) {
	try {
		const trimmed = expression.trim();
		const everyMs = parseEveryDescriptorMs(trimmed);
		if (everyMs !== null) {
			return formatDate(new Date(Date.now() + everyMs), 'PPpp', {
				locale: get(dateFnsLocale) as unknown as Locale
			});
		}

		const normalized = CRON_DESCRIPTORS[trimmed.toLowerCase()] ?? trimmed;
		const cron = CronExpressionParser.parse(normalized);
		const cronStr = cron.next().toISOString();
		if (!cronStr) {
			throw new Error(m.settings_invalid_cron());
		}
		return formatDate(cronStr, 'PPpp', {
			locale: get(dateFnsLocale) as unknown as Locale
		});
	} catch {
		return m.settings_invalid_cron();
	}
}

export function parseCron(expression: string): Promise<boolean> {
	return fetch(backendUrl + 'api/upsnap/validate-cron', {
		method: 'POST',
		headers: {
			'Content-Type': 'application/json'
		},
		body: JSON.stringify({
			cron: expression
		})
	})
		.then((response) => {
			return response.ok;
		})
		.catch(() => {
			return false;
		});
}
