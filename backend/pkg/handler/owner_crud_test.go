package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mejaqr/backend/pkg/middleware"
	"github.com/mejaqr/backend/pkg/model"
	"github.com/mejaqr/backend/pkg/repository"
	"github.com/mejaqr/backend/pkg/service"
)

const (
	testCafeID = "11111111-1111-1111-1111-111111111111"
	testCatID  = "22222222-2222-2222-2222-222222222222"
	testItemID = "33333333-3333-3333-3333-333333333333"
	testOldMid = "44444444-4444-4444-4444-444444444444"
	testNewMid = "55555555-5555-5555-5555-555555555555"
)

type fakeCategoryStore struct {
	createFn func(ctx context.Context, cafeID, name, slug string, sortOrder int) (*model.Category, error)
	updateFn func(ctx context.Context, cafeID, categoryID string, name, slug *string, sortOrder *int, isActive *bool) (*model.Category, error)
	deleteFn func(ctx context.Context, cafeID, categoryID string) error
}

func (f *fakeCategoryStore) ListByCafe(context.Context, string) ([]model.Category, error) {
	return []model.Category{}, nil
}

func (f *fakeCategoryStore) Create(ctx context.Context, cafeID, name, slug string, sortOrder int) (*model.Category, error) {
	return f.createFn(ctx, cafeID, name, slug, sortOrder)
}

func (f *fakeCategoryStore) Update(ctx context.Context, cafeID, categoryID string, name, slug *string, sortOrder *int, isActive *bool) (*model.Category, error) {
	return f.updateFn(ctx, cafeID, categoryID, name, slug, sortOrder, isActive)
}

func (f *fakeCategoryStore) Delete(ctx context.Context, cafeID, categoryID string) error {
	return f.deleteFn(ctx, cafeID, categoryID)
}

type fakeMenuStore struct {
	createFn func(ctx context.Context, p repository.CreateMenuItemParams) (*model.MenuItem, error)
	updateFn func(ctx context.Context, cafeID, itemID string, p repository.UpdateMenuItemParams) (*model.MenuItem, string, error)
	deleteFn func(ctx context.Context, cafeID, itemID string) (string, error)
}

func (f *fakeMenuStore) ListByCafe(context.Context, string) ([]model.MenuItem, error) {
	return []model.MenuItem{}, nil
}

func (f *fakeMenuStore) Create(ctx context.Context, p repository.CreateMenuItemParams) (*model.MenuItem, error) {
	return f.createFn(ctx, p)
}

func (f *fakeMenuStore) Update(ctx context.Context, cafeID, itemID string, p repository.UpdateMenuItemParams) (*model.MenuItem, string, error) {
	return f.updateFn(ctx, cafeID, itemID, p)
}

func (f *fakeMenuStore) SetSoldOut(context.Context, string, string, bool) (int64, error) {
	return 1, nil
}

func (f *fakeMenuStore) Delete(ctx context.Context, cafeID, itemID string) (string, error) {
	return f.deleteFn(ctx, cafeID, itemID)
}

type fakeMediaCleaner struct {
	calls []struct {
		id     string
		cafeID string
	}
}

func (f *fakeMediaCleaner) DeleteUnusedByIDAndCafe(_ context.Context, id, cafeID string) error {
	f.calls = append(f.calls, struct {
		id     string
		cafeID string
	}{id: id, cafeID: cafeID})
	return nil
}

func newTestRouterWithAuth(register func(chi.Router)) (*chi.Mux, string) {
	authSvc := service.NewAuthService("test-secret-key-with-at-least-32-chars", time.Hour)
	token, err := authSvc.GenerateToken(testCafeID, "kopi-test", "owner@example.com")
	if err != nil {
		panic(err)
	}
	r := chi.NewRouter()
	r.Group(func(pr chi.Router) {
		pr.Use(middleware.RequireOwnerAuth(authSvc))
		register(pr)
	})
	return r, token
}

func doAuthRequest(r http.Handler, method, target, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestExtractMediaAssetID(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		wantID string
		wantOK bool
	}{
		{name: "relative path", input: "/api/v1/media/" + testOldMid, wantID: testOldMid, wantOK: true},
		{name: "relative with query", input: "/api/v1/media/" + testOldMid + "?v=2", wantID: testOldMid, wantOK: true},
		{name: "absolute url", input: "https://mejaqr-api-xi.vercel.app/api/v1/media/" + testNewMid, wantID: testNewMid, wantOK: true},
		{name: "preset svg", input: "/images/menu/iced-coffee.svg", wantOK: false},
		{name: "invalid uuid", input: "/api/v1/media/not-a-uuid", wantOK: false},
		{name: "extra segment", input: "/api/v1/media/" + testOldMid + "/extra", wantOK: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotID, gotOK := ExtractMediaAssetID(tc.input)
			if gotOK != tc.wantOK || gotID != tc.wantID {
				t.Fatalf("ExtractMediaAssetID(%q) = (%q, %v), want (%q, %v)", tc.input, gotID, gotOK, tc.wantID, tc.wantOK)
			}
		})
	}
}

func TestOptionalNullableStringUnmarshal(t *testing.T) {
	var omitted struct {
		CategoryID OptionalNullableString `json:"category_id"`
	}
	if err := json.Unmarshal([]byte(`{}`), &omitted); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if omitted.CategoryID.Set {
		t.Fatalf("expected Set=false when omitted")
	}

	var cleared struct {
		CategoryID OptionalNullableString `json:"category_id"`
	}
	if err := json.Unmarshal([]byte(`{"category_id": null}`), &cleared); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cleared.CategoryID.Set || cleared.CategoryID.Value != nil {
		t.Fatalf("expected Set=true and Value=nil for null")
	}

	var empty struct {
		CategoryID OptionalNullableString `json:"category_id"`
	}
	if err := json.Unmarshal([]byte(`{"category_id": "   "}`), &empty); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !empty.CategoryID.Set || empty.CategoryID.Value != nil {
		t.Fatalf("expected Set=true and Value=nil for blank string")
	}

	var setVal struct {
		CategoryID OptionalNullableString `json:"category_id"`
	}
	if err := json.Unmarshal([]byte(`{"category_id": "`+testCatID+`"}`), &setVal); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !setVal.CategoryID.Set || setVal.CategoryID.Value == nil || *setVal.CategoryID.Value != testCatID {
		t.Fatalf("expected Set=true and Value=%q", testCatID)
	}
}

func TestOwnerCategoryHandlerCRUDValidation(t *testing.T) {
	var gotCafeID string
	var gotName string
	var gotSlug string
	store := &fakeCategoryStore{
		createFn: func(_ context.Context, cafeID, name, slug string, _ int) (*model.Category, error) {
			if strings.EqualFold(name, "Kopi") {
				return nil, repository.ErrDuplicateCategory
			}
			return &model.Category{ID: testCatID, CafeID: cafeID, Name: name, Slug: slug}, nil
		},
		updateFn: func(_ context.Context, cafeID, _ string, name, slug *string, _ *int, _ *bool) (*model.Category, error) {
			gotCafeID = cafeID
			if name != nil {
				gotName = *name
			}
			if slug != nil {
				gotSlug = *slug
			}
			return &model.Category{ID: testCatID, CafeID: cafeID, Name: gotName, Slug: gotSlug}, nil
		},
		deleteFn: func(_ context.Context, _, categoryID string) error {
			if categoryID == testCatID {
				return &repository.CategoryInUseError{Count: 3}
			}
			return nil
		},
	}

	h := NewOwnerCategoryHandler(store)
	router, token := newTestRouterWithAuth(func(r chi.Router) {
		r.Post("/categories", h.Create)
		r.Patch("/categories/{id}", h.Update)
		r.Delete("/categories/{id}", h.Delete)
	})

	if rec := doAuthRequest(router, http.MethodPost, "/categories", token, `{"name":"  "}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty create expected 400, got %d", rec.Code)
	}

	if rec := doAuthRequest(router, http.MethodPost, "/categories", token, `{"name":"Kopi"}`); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate create expected 409, got %d", rec.Code)
	}

	if rec := doAuthRequest(router, http.MethodPatch, "/categories/bad-id", token, `{"name":"Baru"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid id update expected 400, got %d", rec.Code)
	}

	if rec := doAuthRequest(router, http.MethodPatch, "/categories/"+testCatID, token, `{}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty patch expected 400, got %d", rec.Code)
	}

	if rec := doAuthRequest(router, http.MethodPatch, "/categories/"+testCatID, token, `{"name":"   "}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("blank name patch expected 400, got %d", rec.Code)
	}

	rec := doAuthRequest(router, http.MethodPatch, "/categories/"+testCatID, token, `{"name":"  Kopi Susu  "}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid patch expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	if gotCafeID != testCafeID || gotName != "Kopi Susu" || gotSlug != "kopi-susu" {
		t.Fatalf("unexpected update args cafe=%q name=%q slug=%q", gotCafeID, gotName, gotSlug)
	}

	delInUse := doAuthRequest(router, http.MethodDelete, "/categories/"+testCatID, token, "")
	if delInUse.Code != http.StatusConflict {
		t.Fatalf("delete in-use expected 409, got %d", delInUse.Code)
	}
	wantMsg := "Kategori masih memiliki 3 menu. Pindahkan atau hapus menu terlebih dahulu."
	if !strings.Contains(delInUse.Body.String(), wantMsg) {
		t.Fatalf("expected message containing %q, got %s", wantMsg, delInUse.Body.String())
	}

	delFree := doAuthRequest(router, http.MethodDelete, "/categories/"+testItemID, token, "")
	if delFree.Code != http.StatusNoContent {
		t.Fatalf("delete unused expected 204, got %d", delFree.Code)
	}
}

func TestOwnerMenuHandlerUpdateAndMediaCleanup(t *testing.T) {
	var lastUpdate repository.UpdateMenuItemParams
	var lastCafeID string
	menuStore := &fakeMenuStore{
		createFn: func(_ context.Context, p repository.CreateMenuItemParams) (*model.MenuItem, error) {
			if p.CategoryID != nil && *p.CategoryID == testNewMid {
				return nil, repository.ErrCategoryNotFound
			}
			return &model.MenuItem{ID: testItemID, CafeID: p.CafeID, CategoryID: p.CategoryID, Name: p.Name, Price: p.Price}, nil
		},
		updateFn: func(_ context.Context, cafeID, _ string, p repository.UpdateMenuItemParams) (*model.MenuItem, string, error) {
			lastCafeID = cafeID
			lastUpdate = p
			if p.SetCategory && p.CategoryID != nil && *p.CategoryID == testNewMid {
				return nil, "", repository.ErrCategoryNotFound
			}
			img := "/api/v1/media/" + testOldMid
			if p.ImageURL != nil {
				img = *p.ImageURL
			}
			return &model.MenuItem{
				ID:       testItemID,
				CafeID:   cafeID,
				ImageURL: img,
			}, "/api/v1/media/" + testOldMid, nil
		},
		deleteFn: func(_ context.Context, _, _ string) (string, error) {
			return "/api/v1/media/" + testOldMid, nil
		},
	}

	cleaner := &fakeMediaCleaner{}
	h := NewOwnerMenuHandler(menuStore, cleaner)
	router, token := newTestRouterWithAuth(func(r chi.Router) {
		r.Post("/menu-items", h.Create)
		r.Patch("/menu-items/{id}", h.Update)
		r.Delete("/menu-items/{id}", h.Delete)
	})

	if rec := doAuthRequest(router, http.MethodPost, "/menu-items", token, `{"name":"Kopi","price":-100}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("negative price create expected 400, got %d", rec.Code)
	}

	if rec := doAuthRequest(router, http.MethodPost, "/menu-items", token, `{"name":"Kopi","price":15000,"category_id":"`+testNewMid+`"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("foreign category create expected 400, got %d", rec.Code)
	}

	if rec := doAuthRequest(router, http.MethodPatch, "/menu-items/"+testItemID, token, `{"name":"  "}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("blank name patch expected 400, got %d", rec.Code)
	}

	if rec := doAuthRequest(router, http.MethodPatch, "/menu-items/"+testItemID, token, `{"price":-1}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("negative price patch expected 400, got %d", rec.Code)
	}

	if rec := doAuthRequest(router, http.MethodPatch, "/menu-items/"+testItemID, token, `{"category_id":"`+testNewMid+`"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("foreign category patch expected 400, got %d", rec.Code)
	}

	// Same image URL should NOT trigger cleanup
	recSame := doAuthRequest(router, http.MethodPatch, "/menu-items/"+testItemID, token, `{"image_url":"/api/v1/media/`+testOldMid+`"}`)
	if recSame.Code != http.StatusOK {
		t.Fatalf("same image patch expected 200, got %d", recSame.Code)
	}
	if len(cleaner.calls) != 0 {
		t.Fatalf("expected 0 cleanup calls when image unchanged, got %d", len(cleaner.calls))
	}

	// Clearing category_id + replacing image URL should trigger cleanup
	recReplace := doAuthRequest(
		router,
		http.MethodPatch,
		"/menu-items/"+testItemID,
		token,
		`{"category_id":null,"name":"  Latte Baru  ","price":28000,"image_url":"/api/v1/media/`+testNewMid+`"}`,
	)
	if recReplace.Code != http.StatusOK {
		t.Fatalf("replace image patch expected 200, got %d (%s)", recReplace.Code, recReplace.Body.String())
	}
	if lastCafeID != testCafeID || !lastUpdate.SetCategory || lastUpdate.CategoryID != nil {
		t.Fatalf("expected cafe=%q and category cleared, got cafe=%q set=%v val=%v", testCafeID, lastCafeID, lastUpdate.SetCategory, lastUpdate.CategoryID)
	}
	if lastUpdate.Name == nil || *lastUpdate.Name != "Latte Baru" {
		t.Fatalf("expected trimmed name 'Latte Baru', got %v", lastUpdate.Name)
	}
	if len(cleaner.calls) != 1 || cleaner.calls[0].id != testOldMid || cleaner.calls[0].cafeID != testCafeID {
		t.Fatalf("expected cleanup call for (%q, %q), got %+v", testOldMid, testCafeID, cleaner.calls)
	}

	// Delete menu item should also clean up old media
	recDel := doAuthRequest(router, http.MethodDelete, "/menu-items/"+testItemID, token, "")
	if recDel.Code != http.StatusNoContent {
		t.Fatalf("delete expected 204, got %d", recDel.Code)
	}
	if len(cleaner.calls) != 2 || cleaner.calls[1].id != testOldMid {
		t.Fatalf("expected cleanup on delete, got %+v", cleaner.calls)
	}

	// Reject unsafe javascript: image_url
	if rec := doAuthRequest(router, http.MethodPatch, "/menu-items/"+testItemID, token, `{"image_url":"javascript:alert(1)"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("javascript image_url expected 400, got %d", rec.Code)
	}
}

type fakeCafeStore struct {
	updateFn func(ctx context.Context, cafeID string, p repository.UpdateCafeParams) (*model.CafeProfile, string, string, error)
}

func (f *fakeCafeStore) GetByID(_ context.Context, id string) (*model.CafeProfile, error) {
	return &model.CafeProfile{ID: id}, nil
}

func (f *fakeCafeStore) Update(ctx context.Context, cafeID string, p repository.UpdateCafeParams) (*model.CafeProfile, string, string, error) {
	return f.updateFn(ctx, cafeID, p)
}

func TestValidateSafeURLAndInstagram(t *testing.T) {
	if _, err := ValidateSafeURL("javascript:alert(1)", false); err == nil {
		t.Fatal("expected javascript: to be rejected")
	}
	if _, err := ValidateSafeURL("data:text/html,hi", true); err == nil {
		t.Fatal("expected data: to be rejected")
	}
	if _, err := ValidateSafeURL("//evil.com/x", true); err == nil {
		t.Fatal("expected protocol-relative URL to be rejected")
	}
	if got, err := ValidateSafeURL("/api/v1/media/"+testOldMid, true); err != nil || got == "" {
		t.Fatalf("expected relative media path to pass, got %q err=%v", got, err)
	}
	if got, err := ValidateSafeURL("https://maps.google.com/?q=kopi", false); err != nil || got == "" {
		t.Fatalf("expected https URL to pass, got %q err=%v", got, err)
	}
	if _, err := ValidateInstagramInput("javascript:alert(1)"); err == nil {
		t.Fatal("expected javascript: Instagram input to be rejected")
	}
	if got, err := ValidateInstagramInput("@kopisenja.id"); err != nil || got != "@kopisenja.id" {
		t.Fatalf("expected handle to pass, got %q err=%v", got, err)
	}
}

func TestOwnerCafeHandlerValidationAndMediaCleanup(t *testing.T) {
	store := &fakeCafeStore{
		updateFn: func(_ context.Context, cafeID string, p repository.UpdateCafeParams) (*model.CafeProfile, string, string, error) {
			logo := "/api/v1/media/" + testOldMid
			if p.LogoURL != nil {
				logo = *p.LogoURL
			}
			promo := "/api/v1/media/" + testOldMid
			if p.PromoImageURL != nil {
				promo = *p.PromoImageURL
			}
			return &model.CafeProfile{ID: cafeID, LogoURL: logo, PromoImageURL: promo}, "/api/v1/media/" + testOldMid, "/api/v1/media/" + testNewMid, nil
		},
	}
	cleaner := &fakeMediaCleaner{}
	h := NewOwnerCafeHandler(store, cleaner)
	router, token := newTestRouterWithAuth(func(r chi.Router) {
		r.Patch("/cafe", h.Update)
	})

	if rec := doAuthRequest(router, http.MethodPatch, "/cafe", token, `{"google_maps_url":"javascript:alert(1)"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("javascript maps url expected 400, got %d", rec.Code)
	}
	if rec := doAuthRequest(router, http.MethodPatch, "/cafe", token, `{"google_review_url":"data:text/html,x"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("data review url expected 400, got %d", rec.Code)
	}
	if rec := doAuthRequest(router, http.MethodPatch, "/cafe", token, `{"instagram_url":"javascript:alert(1)"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("javascript instagram expected 400, got %d", rec.Code)
	}
	if rec := doAuthRequest(router, http.MethodPatch, "/cafe", token, `{"name":"   "}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("blank cafe name expected 400, got %d", rec.Code)
	}
	if rec := doAuthRequest(router, http.MethodPatch, "/cafe", token, `{"whatsapp_number":"62812345678901234567890"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("oversized whatsapp expected 400, got %d", rec.Code)
	}
	if rec := doAuthRequest(router, http.MethodPatch, "/cafe", token, `{"operating_hours":{"mon":{"open":"25:00","close":"22:00","closed":false},"tue":{"open":"08:00","close":"22:00","closed":false},"wed":{"open":"08:00","close":"22:00","closed":false},"thu":{"open":"08:00","close":"22:00","closed":false},"fri":{"open":"08:00","close":"22:00","closed":false},"sat":{"open":"08:00","close":"22:00","closed":false},"sun":{"open":"08:00","close":"22:00","closed":false}}}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid operating hours expected 400, got %d", rec.Code)
	}

	rec := doAuthRequest(router, http.MethodPatch, "/cafe", token, `{"logo_url":"/api/v1/media/`+testNewMid+`","promo_image_url":""}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid update expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	if len(cleaner.calls) != 2 {
		t.Fatalf("expected 2 media cleanup calls (logo + promo), got %+v", cleaner.calls)
	}
	if cleaner.calls[0].id != testOldMid || cleaner.calls[1].id != testNewMid {
		t.Fatalf("unexpected cleanup IDs: %+v", cleaner.calls)
	}
}

func TestEtagMatches(t *testing.T) {
	if !etagMatches(`"v3-open-08-00-22-00"`, `"v3-open-08-00-22-00"`) {
		t.Fatal("expected exact match")
	}
	if !etagMatches(`W/"v3-open-08-00-22-00"`, `"v3-open-08-00-22-00"`) {
		t.Fatal("expected weak match")
	}
	if !etagMatches(`"other", "v3-open-08-00-22-00"`, `"v3-open-08-00-22-00"`) {
		t.Fatal("expected list match")
	}
	if !etagMatches(`*`, `"v3-open-08-00-22-00"`) {
		t.Fatal("expected wildcard match")
	}
	if etagMatches(`"v3-closed-08-00-22-00"`, `"v3-open-08-00-22-00"`) {
		t.Fatal("expected mismatch when open status flips")
	}
}
