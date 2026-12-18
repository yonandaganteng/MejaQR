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

export function normalizeInstagramUrl(raw: string): string {
	const trimmed = raw.trim();
	if (!trimmed) return '';
	if (trimmed.startsWith('http://') || trimmed.startsWith('https://')) {
		return trimmed;
	}
	const handle = trimmed.replace(/^@/, '').replace(/^instagram\.com\//i, '').replace(/\/+$/, '');
	if (!handle) return '';
	return `https://instagram.com/${handle}`;
}
