export function normalizeWhatsappDigits(raw: string): string {
	const digits = raw.replace(/\D/g, '');
	if (!digits) return '';
	if (digits.startsWith('0')) {
		return '62' + digits.slice(1);
	}
	if (digits.startsWith('8')) {
		return '62' + digits;
	}
	return digits;
}

export function buildReservationWhatsappUrl(whatsappNumber: string, cafeName: string): string {
	const phone = normalizeWhatsappDigits(whatsappNumber);
	if (!phone) return '';
	const text = `Halo ${cafeName}, saya mau reservasi meja.`;
	return `https://wa.me/${phone}?text=${encodeURIComponent(text)}`;
}

export function safeExternalUrl(raw: string): string {
	const trimmed = raw.trim();
	if (!trimmed) return '';
	try {
		const parsed = new URL(trimmed);
		if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
			return parsed.toString();
		}
		return '';
	} catch {
		return '';
	}
}

export function normalizeInstagramUrl(raw: string): string {
	const trimmed = raw.trim();
	if (!trimmed || trimmed.startsWith('//')) return '';
	if (trimmed.includes(':')) {
		return safeExternalUrl(trimmed);
	}
	const handle = trimmed.replace(/^@/, '').replace(/^instagram\.com\//i, '').replace(/\/+$/, '');
	if (!handle) return '';
	return `https://instagram.com/${handle}`;
}
