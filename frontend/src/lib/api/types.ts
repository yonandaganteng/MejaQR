export type DayKey = 'mon' | 'tue' | 'wed' | 'thu' | 'fri' | 'sat' | 'sun';

export interface DayOperatingHours {
	open: string; // HH:mm
	close: string; // HH:mm
	closed: boolean;
}

export type OperatingHours = Record<DayKey, DayOperatingHours>;

export interface CafeProfile {
	id: string;
	slug: string;
	name: string;
	description: string;
	logo_url: string;
	whatsapp_number: string;
	instagram_url: string;
	google_maps_url: string;
	google_review_url: string;
	google_rating: number;
	google_review_count: number;
	timezone: string;
	is_force_closed: boolean;
	is_open_now?: boolean;
	today_hours?: string;
	operating_hours: OperatingHours;
	promo_active: boolean;
	promo_title: string;
	promo_description: string;
	promo_image_url: string;
	wifi_ssid: string;
	wifi_password: string;
	menu_version: number;
}

export interface Category {
	id: string;
	cafe_id?: string;
	name: string;
	slug: string;
	sort_order: number;
	is_active?: boolean;
}

export interface MenuItem {
	id: string;
	cafe_id?: string;
	category_id: string | null;
	name: string;
	description: string;
	price: number;
	image_url: string;
	is_best_seller: boolean;
	is_sold_out: boolean;
	is_available?: boolean;
	sort_order: number;
}

export interface PublicCafeResponse {
	cafe: CafeProfile;
	categories: Category[];
	menu_items: MenuItem[];
}

export interface InternalReviewInput {
	rating: number;
	comment: string;
	customer_name?: string;
	customer_contact?: string;
}

export interface InternalReview extends InternalReviewInput {
	id: string;
	cafe_id: string;
	is_resolved: boolean;
	created_at: string;
}

export type AnalyticsEventType =
	| 'page_view'
	| 'gmaps_click'
	| 'review_redirect'
	| 'internal_review';

export interface AnalyticsEventInput {
	event_type: AnalyticsEventType;
	metadata?: Record<string, string | number | boolean>;
}

export interface AuthResponse {
	token: string;
	cafe: CafeProfile;
}

export interface AuthMeResponse {
	email: string;
	cafe: CafeProfile;
}

export interface RegisterOwnerInput {
	cafe_name: string;
	slug?: string;
	whatsapp_number?: string;
	email: string;
	password: string;
}

export type UpdateCafeInput = Partial<
	Omit<CafeProfile, 'id' | 'slug' | 'menu_version' | 'is_open_now' | 'today_hours'>
>;

export interface CreateCategoryInput {
	name: string;
	slug?: string;
	sort_order?: number;
}

export interface UpdateCategoryInput {
	name?: string;
	slug?: string;
	sort_order?: number;
	is_active?: boolean;
}

export interface CreateMenuItemInput {
	category_id: string | null;
	name: string;
	description: string;
	price: number;
	image_url: string;
	is_best_seller: boolean;
	is_sold_out?: boolean;
	sort_order?: number;
}

export interface UpdateMenuItemInput {
	category_id?: string | null;
	name?: string;
	description?: string;
	price?: number;
	image_url?: string;
	is_best_seller?: boolean;
	is_sold_out?: boolean;
	is_available?: boolean;
	sort_order?: number;
}

export interface ToggleSoldOutResponse {
	id: string;
	is_sold_out: boolean;
	menu_version: number;
}

export interface UploadedImageResponse {
	id?: string;
	url?: string;
	image_url: string;
	width: number;
	height: number;
	size_bytes: number;
}

export interface AnalyticsSummary {
	days: number;
	page_views: number;
	gmaps_clicks: number;
	review_redirects: number;
	internal_reviews: number;
}
