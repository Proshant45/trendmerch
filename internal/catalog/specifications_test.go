package catalog

import (
	"errors"
	"testing"
)

func TestProductSpecificationsCRUDAndOrdering(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(repo)
	category, _ := service.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Merchandise"})
	product, _ := service.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Travel Mug", BasePrice: intPtr(75000)})

	capacity, err := service.CreateProductSpecification(t.Context(), product.ID, ProductSpecificationInput{Label: " Capacity ", Value: " 350 ml ", SortOrder: 1})
	if err != nil || capacity.Label != "Capacity" || capacity.Value != "350 ml" {
		t.Fatalf("unexpected capacity specification: %#v err=%v", capacity, err)
	}
	material, err := service.CreateProductSpecification(t.Context(), product.ID, ProductSpecificationInput{Label: "Material", Value: "Ceramic", SortOrder: 0})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := service.CreateProductSpecification(t.Context(), product.ID, ProductSpecificationInput{Label: "material", Value: "Steel", SortOrder: 2}); !errors.Is(err, ErrDuplicateProductSpecification) {
		t.Fatalf("expected duplicate label error, got %v", err)
	}

	values, err := service.ReorderProductSpecifications(t.Context(), product.ID, ReorderProductSpecificationsRequest{SpecificationIDs: []string{capacity.ID, material.ID}})
	if err != nil || len(values) != 2 || values[0].ID != capacity.ID || values[0].SortOrder != 0 {
		t.Fatalf("unexpected reordered specifications: %#v err=%v", values, err)
	}

	updated, err := service.UpdateProductSpecification(t.Context(), material.ID, UpdateProductSpecificationRequest{Label: "Finish", Value: "Glossy"})
	if err != nil || updated.Label != "Finish" {
		t.Fatalf("unexpected update: %#v err=%v", updated, err)
	}

	if err := service.DeleteProductSpecification(t.Context(), capacity.ID); err != nil {
		t.Fatal(err)
	}
	values, _ = service.ListProductSpecifications(t.Context(), product.ID)
	if len(values) != 1 || values[0].ID != material.ID {
		t.Fatalf("unexpected specifications after delete: %#v", values)
	}
}

func TestProductSpecificationValidation(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(repo)
	category, _ := service.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Merchandise"})
	product, _ := service.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Poster", BasePrice: intPtr(50000)})

	for _, input := range []ProductSpecificationInput{
		{Label: "", Value: "A3"},
		{Label: "Size", Value: ""},
		{Label: "Size", Value: "A3", SortOrder: -1},
	} {
		if _, err := service.CreateProductSpecification(t.Context(), product.ID, input); !errors.Is(err, ErrInvalidProductSpecification) {
			t.Fatalf("expected invalid specification for %#v, got %v", input, err)
		}
	}
}

func TestProductDetailResponsesIncludeSpecificationsButListsDoNot(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(repo)
	category, _ := service.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Merchandise"})
	product, _ := service.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Canvas Bag", BasePrice: intPtr(90000)})
	_, _ = service.CreateProductSpecification(t.Context(), product.ID, ProductSpecificationInput{Label: "Material", Value: "Canvas"})

	detail, err := service.GetProduct(t.Context(), product.ID)
	if err != nil || len(detail.Specifications) != 1 {
		t.Fatalf("admin detail omitted specifications: %#v err=%v", detail, err)
	}
	list, err := service.ListProducts(t.Context(), ProductFilter{})
	if err != nil || len(list) != 1 || len(list[0].Specifications) != 0 {
		t.Fatalf("admin list unexpectedly included specifications: %#v err=%v", list, err)
	}
}
