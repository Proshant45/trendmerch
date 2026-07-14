package catalog

import "testing"

func TestSafeInternalHeroDestination(t *testing.T) {
	t.Parallel()
	valid := []string{"/shop", "/shop?category=hoodies", "/drop#current", "/"}
	invalid := []string{"", "shop", "https://example.com", "//example.com", `/\\example.com`, "/shop\nnext"}
	for _, value := range valid {
		if !isSafeInternalDestination(value) {
			t.Errorf("expected %q to be valid", value)
		}
	}
	for _, value := range invalid {
		if isSafeInternalDestination(value) {
			t.Errorf("expected %q to be invalid", value)
		}
	}
}

func TestActiveHeroSlideRequiresDesktopArtworkAndAltText(t *testing.T) {
	t.Parallel()
	slide := &HeroSlide{DestinationURL: "/shop", Status: HeroSlideStatusActive}
	if err := validateHeroSlide(slide); err != ErrHeroSlideNotActivatable {
		t.Fatalf("expected activation error, got %v", err)
	}
	slide.DesktopObjectKey = "hero-slides/example.webp"
	slide.DesktopImageURL = "https://cdn.example.com/hero-slides/example.webp"
	slide.AltText = "Campaign artwork"
	if err := validateHeroSlide(slide); err != nil {
		t.Fatalf("expected valid active slide, got %v", err)
	}
}

func TestInactiveHeroSlideMayBePreparedWithoutArtwork(t *testing.T) {
	t.Parallel()
	slide := &HeroSlide{DestinationURL: "/shop", Status: HeroSlideStatusInactive}
	if err := validateHeroSlide(slide); err != nil {
		t.Fatalf("expected valid inactive slide, got %v", err)
	}
}

func TestHeroSlideLifecycleAndPublicOrdering(t *testing.T) {
	repo := newFakeRepository()
	svc := NewServiceWithImageSigner(repo, fakeImageSigner{})

	draft, err := svc.CreateHeroSlide(t.Context(), CreateHeroSlideRequest{Status: HeroSlideStatusInactive})
	if err != nil {
		t.Fatalf("create incomplete draft: %v", err)
	}
	if draft.Status != HeroSlideStatusInactive {
		t.Fatalf("expected inactive draft, got %s", draft.Status)
	}

	for _, sortOrder := range []int{20, 10} {
		_, err = svc.CreateHeroSlide(t.Context(), CreateHeroSlideRequest{
			DesktopObjectKey: "hero-slides/active-" + string(rune('a'+sortOrder)) + ".webp",
			DesktopImageURL:  "https://cdn.example.com/hero.webp", AltText: "Campaign", DestinationURL: "/shop",
			SortOrder: sortOrder, Status: HeroSlideStatusActive,
		})
		if err != nil {
			t.Fatalf("create active slide: %v", err)
		}
	}
	public, err := svc.ListPublicHeroSlides(t.Context())
	if err != nil {
		t.Fatalf("list public slides: %v", err)
	}
	if len(public) != 2 || public[0].SortOrder != 10 || public[1].SortOrder != 20 {
		t.Fatalf("unexpected public ordering: %#v", public)
	}
	if err := svc.DeleteHeroSlide(t.Context(), draft.ID); err != nil {
		t.Fatalf("archive draft: %v", err)
	}
	adminSlides, _ := svc.ListHeroSlides(t.Context())
	if len(adminSlides) != 2 {
		t.Fatalf("expected archived slide excluded, got %d", len(adminSlides))
	}
}

func TestCategoryImageUploadSaveAndRemove(t *testing.T) {
	repo := newFakeRepository()
	svc := NewServiceWithImageSigner(repo, fakeImageSigner{})
	category, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Bags"})
	if err != nil {
		t.Fatal(err)
	}
	upload, err := svc.CreateCategoryImageUploadURL(t.Context(), category.ID, CreateImageUploadURLRequest{ContentType: "image/webp", ContentLength: 100})
	if err != nil {
		t.Fatalf("prepare upload: %v", err)
	}
	wantPrefix := "categories/" + category.ID + "/"
	if len(upload.ObjectKey) <= len(wantPrefix) || upload.ObjectKey[:len(wantPrefix)] != wantPrefix {
		t.Fatalf("unexpected object key %q", upload.ObjectKey)
	}
	saved, err := svc.SetCategoryImage(t.Context(), category.ID, SetCategoryImageRequest{ObjectKey: upload.ObjectKey, URL: upload.PublicURL, AltText: "Canvas tote"})
	if err != nil || saved.ImageURL == "" || saved.ImageAltText != "Canvas tote" {
		t.Fatalf("save category image: %#v, %v", saved, err)
	}
	removed, err := svc.DeleteCategoryImage(t.Context(), category.ID)
	if err != nil || removed.ImageObjectKey != "" || removed.ImageURL != "" {
		t.Fatalf("remove category image: %#v, %v", removed, err)
	}
}
