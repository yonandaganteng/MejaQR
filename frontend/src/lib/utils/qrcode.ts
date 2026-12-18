import QRCode from 'qrcode';

export interface QrRenderOptions {
	size?: number;
	margin?: number;
}

function getThemeQrColors(): { dark: string; light: string; border: string; muted: string } {
	// Fallback tokens synced with app.css :root
	const defaults = {
		dark: 'var(--color-ink-primary)',
		light: 'var(--color-surface-card)',
		border: 'var(--color-border-hairline)',
		muted: 'var(--color-ink-muted)'
	};

	if (typeof window === 'undefined') return defaults;

	const styles = getComputedStyle(document.documentElement);
	return {
		dark: styles.getPropertyValue('--color-ink-primary').trim() || defaults.dark,
		light: styles.getPropertyValue('--color-surface-card').trim() || defaults.light,
		border: styles.getPropertyValue('--color-border-hairline').trim() || defaults.border,
		muted: styles.getPropertyValue('--color-ink-muted').trim() || defaults.muted
	};
}

export async function generateQrDataUrl(text: string, options: QrRenderOptions = {}): Promise<string> {
	const colors = getThemeQrColors();
	return QRCode.toDataURL(text, {
		width: options.size ?? 512,
		margin: options.margin ?? 2,
		errorCorrectionLevel: 'M',
		color: {
			dark: colors.dark,
			light: colors.light
		}
	});
}

export async function generateQrSvgString(text: string, options: QrRenderOptions = {}): Promise<string> {
	const colors = getThemeQrColors();
	return QRCode.toString(text, {
		type: 'svg',
		width: options.size ?? 512,
		margin: options.margin ?? 2,
		errorCorrectionLevel: 'M',
		color: {
			dark: colors.dark,
			light: colors.light
		}
	});
}

export function triggerDownload(url: string, filename: string): void {
	const link = document.createElement('a');
	link.href = url;
	link.download = filename;
	document.body.appendChild(link);
	link.click();
	document.body.removeChild(link);
}

export async function downloadQrPng(
	urlToEncode: string,
	filename: string,
	label?: string
): Promise<void> {
	const colors = getThemeQrColors();
	const qrDataUrl = await generateQrDataUrl(urlToEncode, { size: 768, margin: 2 });

	if (!label) {
		triggerDownload(qrDataUrl, filename);
		return;
	}

	const canvas = document.createElement('canvas');
	canvas.width = 900;
	canvas.height = 1080;
	const ctx = canvas.getContext('2d');
	if (!ctx) {
		triggerDownload(qrDataUrl, filename);
		return;
	}

	ctx.fillStyle = colors.light;
	ctx.fillRect(0, 0, canvas.width, canvas.height);

	ctx.strokeStyle = colors.border;
	ctx.lineWidth = 4;
	ctx.strokeRect(24, 24, canvas.width - 48, canvas.height - 48);

	const img = new Image();
	await new Promise<void>((resolve, reject) => {
		img.onload = () => resolve();
		img.onerror = () => reject(new Error('Failed to load QR image'));
		img.src = qrDataUrl;
	});

	ctx.drawImage(img, 80, 90, 740, 740);

	ctx.fillStyle = colors.dark;
	ctx.textAlign = 'center';
	ctx.font = 'bold 46px sans-serif'; // ds-allow-hardcode (900x1080 print canvas)
	ctx.fillText(label, canvas.width / 2, 908);

	ctx.fillStyle = colors.muted;
	ctx.font = '26px sans-serif'; // ds-allow-hardcode (900x1080 print canvas)
	ctx.fillText('Scan untuk lihat menu digital · MejaQR', canvas.width / 2, 972);

	triggerDownload(canvas.toDataURL('image/png'), filename);
}

export async function downloadQrSvg(urlToEncode: string, filename: string): Promise<void> {
	const svg = await generateQrSvgString(urlToEncode, { size: 512, margin: 2 });
	const blob = new Blob([svg], { type: 'image/svg+xml;charset=utf-8' });
	const blobUrl = URL.createObjectURL(blob);
	try {
		triggerDownload(blobUrl, filename);
	} finally {
		setTimeout(() => URL.revokeObjectURL(blobUrl), 1000);
	}
}
