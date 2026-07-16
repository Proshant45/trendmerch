package catalog

import (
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
