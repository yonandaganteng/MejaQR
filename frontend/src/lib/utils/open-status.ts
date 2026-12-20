import type { CafeProfile, DayKey } from '#lib/api/types';

export interface OpenStatusResult {
	isOpen: boolean;
	statusText: 'Buka' | 'Tutup';
	todayHours: string;
	detailText: string;
}

const WEEKDAY_MAP: Record<string, DayKey> = {
	Mon: 'mon',
	Tue: 'tue',
	Wed: 'wed',
	Thu: 'thu',
	Fri: 'fri',
	Sat: 'sat',
	Sun: 'sun'
};

function toMinutes(hhmm: string): number | null {
	const parts = hhmm.trim().split(':');
	if (parts.length !== 2) return null;
	const h = Number.parseInt(parts[0], 10);
	const m = Number.parseInt(parts[1], 10);
	if (Number.isNaN(h) || Number.isNaN(m) || h < 0 || h > 23 || m < 0 || m > 59) {
		return null;
	}
	return h * 60 + m;
}

export function computeOpenStatus(cafe: CafeProfile, now: Date = new Date()): OpenStatusResult {
	const tz = cafe.timezone || 'Asia/Jakarta';

	let dayKey: DayKey = 'mon';
	let currentMinutes = 0;

	try {
		const parts = new Intl.DateTimeFormat('en-US', {
			timeZone: tz,
			weekday: 'short',
			hour: '2-digit',
			minute: '2-digit',
			hour12: false
		}).formatToParts(now);

		const weekdayPart = parts.find((p) => p.type === 'weekday')?.value ?? 'Mon';
		const hourPart = Number.parseInt(parts.find((p) => p.type === 'hour')?.value ?? '0', 10);
		const minutePart = Number.parseInt(parts.find((p) => p.type === 'minute')?.value ?? '0', 10);

		dayKey = WEEKDAY_MAP[weekdayPart] ?? 'mon';
		currentMinutes = (hourPart === 24 ? 0 : hourPart) * 60 + minutePart;
	} catch {
		const jsDays: DayKey[] = ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat'];
		dayKey = jsDays[now.getDay()];
		currentMinutes = now.getHours() * 60 + now.getMinutes();
	}

	const schedule = cafe.operating_hours[dayKey];
	const todayHours = schedule.closed ? 'Libur' : `${schedule.open} - ${schedule.close}`;

	if (cafe.is_force_closed) {
		return {
			isOpen: false,
			statusText: 'Tutup',
			todayHours,
			detailText: 'Tutup sementara'
		};
	}

	if (schedule.closed) {
		return {
			isOpen: false,
			statusText: 'Tutup',
			todayHours,
			detailText: 'Hari ini libur'
		};
	}

	const openMin = toMinutes(schedule.open);
	const closeMin = toMinutes(schedule.close);

	if (openMin === null || closeMin === null) {
		return {
			isOpen: false,
			statusText: 'Tutup',
			todayHours,
			detailText: 'Jam belum diatur'
		};
	}

	if (openMin === closeMin) {
		return {
			isOpen: true,
			statusText: 'Buka',
			todayHours: '24 Jam',
			detailText: 'Buka 24 jam'
		};
	}

	const isOpen =
		closeMin > openMin
			? currentMinutes >= openMin && currentMinutes < closeMin
			: currentMinutes >= openMin || currentMinutes < closeMin;

	return {
		isOpen,
		statusText: isOpen ? 'Buka' : 'Tutup',
		todayHours,
		detailText: isOpen ? `Tutup ${schedule.close}` : `Buka ${schedule.open}`
	};
}
