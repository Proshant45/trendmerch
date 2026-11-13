package catalog

import (
	"fmt"
	"testing"
	"time"
)

func TestStorefrontCollectionPublishesOrderedReadyStockProducts(t *testing.T) {
	repo := newFakeRepository()
	repo.products["ready"] = &Product{ID: "ready", Name: "Ready", Slug: "ready", Status: ProductStatusActive, SellingMode: PublicProductSellingModeReadyStock}
	service := NewService(repo)

	collection, err := service.CreateStorefrontCollection(t.Context(), StorefrontCollectionRequest{Name: "Limited collection", Slug: "limited-collection", Status: StorefrontCollectionStatusDraft})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ReplaceStorefrontCollectionProducts(t.Context(), collection.ID, ReplaceStorefrontCollectionProductsRequest{Products: []CollectionProductInput{{ProductID: "ready", SortOrder: 0}}}); err != nil {
		t.Fatal(err)
	}
	collection, err = service.UpdateStorefrontCollection(t.Context(), collection.ID, StorefrontCollectionRequest{Name: collection.Name, Slug: collection.Slug, Description: "Small-run stock.", Status: StorefrontCollectionStatusActive})
	if err != nil {
		t.Fatal(err)
	}

	public, err := service.GetPublicStorefrontCollection(t.Context(), collection.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if len(public.Products) != 1 || public.Products[0].Slug != "ready" {
		t.Fatalf("expected the ready-stock product, got %#v", public.Products)
	}
}

func TestStorefrontCollectionRejectsPreorderMembership(t *testing.T) {
	repo := newFakeRepository()
	repo.products["preorder"] = &Product{ID: "preorder", Status: ProductStatusActive, SellingMode: "preorder"}
	service := NewService(repo)
	collection, err := service.CreateStorefrontCollection(t.Context(), StorefrontCollectionRequest{Name: "Limited", Slug: "limited", Status: StorefrontCollectionStatusDraft})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.ReplaceStorefrontCollectionProducts(t.Context(), collection.ID, ReplaceStorefrontCollectionProductsRequest{Products: []CollectionProductInput{{ProductID: "preorder"}}})
	if err != ErrCollectionProductIneligible {
		t.Fatalf("expected ineligible product error, got %v", err)
	}
}

func TestPublicHomepageOmitsOutOfWindowCollection(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(repo)
	collection, err := service.CreateStorefrontCollection(t.Context(), StorefrontCollectionRequest{Name: "Later", Slug: "later", Status: StorefrontCollectionStatusDraft})
	if err != nil {
		t.Fatal(err)
	}
	starts := time.Now().Add(time.Hour)
	repo.storefrontCollections[collection.ID].Status = StorefrontCollectionStatusActive
	repo.storefrontCollections[collection.ID].StartsAt = &starts

	homepage, err := service.GetPublicHomepage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(homepage.Sections) != 0 {
		t.Fatalf("expected scheduled collection to be hidden, got %#v", homepage.Sections)
	}
}

func TestHomepageReorderRequiresEverySectionExactlyOnce(t *testing.T) {
	repo := newFakeRepository()
	repo.homepageSections["one"] = &HomepageSection{ID: "one", Kind: "new_arrivals"}
	repo.homepageSections["two"] = &HomepageSection{ID: "two", Kind: "on_sale"}
	service := NewService(repo)
	if _, err := service.ReorderHomepageSections(t.Context(), ReorderHomepageSectionsRequest{SectionIDs: []string{"one", "one"}}); err != ErrInvalidHomepageSection {
		t.Fatalf("expected exact reorder validation, got %v", err)
	}
}

func TestPublicHomepageIncludesDiscoveryPayloads(t *testing.T) {
	repo := newFakeRepository()
	repo.categories["category"] = &Category{ID: "category", Name: "T-shirts", Slug: "t-shirts", Status: CategoryStatusActive}
	repo.heroSlides["hero"] = &HeroSlide{ID: "hero", Status: HeroSlideStatusActive, SortOrder: 0}
	for index := 0; index < 7; index++ {
		id := fmt.Sprintf("product-%d", index)
		repo.products[id] = &Product{ID: id, CategoryID: "category", Name: id, Slug: id, Status: ProductStatusActive, SellingMode: PublicProductSellingModeReadyStock, IsFeatured: index == 0, CreatedAt: time.Now().Add(time.Duration(index) * time.Minute)}
	}
	repo.homepageSections["new"] = &HomepageSection{ID: "new", Kind: "new_arrivals", Title: "New", Enabled: true}
	repo.homepageSections["fresh"] = &HomepageSection{ID: "fresh", Kind: "fresh_formats", Title: "Fresh", Enabled: true, SortOrder: 10}
	repo.homepageSections["trending"] = &HomepageSection{ID: "trending", Kind: "trending_now", Title: "Trending", Enabled: true, SortOrder: 20}

	homepage, err := NewService(repo).GetPublicHomepage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(homepage.HeroSlides) != 1 || len(homepage.Categories) != 1 {
		t.Fatalf("expected hero and category discovery payloads, got %#v", homepage)
	}
	if len(homepage.Sections) != 3 || len(homepage.Sections[0].Products) != 3 || len(homepage.Sections[1].Products) != 3 || len(homepage.Sections[2].Products) != 1 {
		t.Fatalf("unexpected section product payloads: %#v", homepage.Sections)
	}
}
