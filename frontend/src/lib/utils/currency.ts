export function formatIDR(amount: number): string {
	return 'Rp ' + new Intl.NumberFormat('id-ID').format(Math.round(amount));
}
