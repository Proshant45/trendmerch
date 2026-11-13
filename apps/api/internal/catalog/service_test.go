package catalog

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
)

type fakeRepository struct {
	categories              map[string]*Category
	products                map[string]*Product
	variants                map[string]*ProductVariant
	images                  map[string]*ProductImage
	options                 map[string][]ProductOption
	heroSlides              map[string]*HeroSlide
	sales                   map[string]*ProductSale
	contentSections         map[string][]ProductContentSection
	specifications          map[string][]ProductSpecification
	storefrontCollections   map[string]*StorefrontCollection
	homepageSections        map[string]*HomepageSection
	usedProducts            map[string]bool
	lastPublicProductFilter PublicProductFilter
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		categories:            make(map[string]*Category),
		products:              make(map[string]*Product),
		variants:              make(map[string]*ProductVariant),
		images:                make(map[string]*ProductImage),
		options:               make(map[string][]ProductOption),
		heroSlides:            make(map[string]*HeroSlide),
		sales:                 make(map[string]*ProductSale),
		contentSections:       make(map[string][]ProductContentSection),
		specifications:        make(map[string][]ProductSpecification),
		storefrontCollections: make(map[string]*StorefrontCollection),
		homepageSections:      make(map[string]*HomepageSection),
		usedProducts:          make(map[string]bool),
	}
}

func (r *fakeRepository) CreateStorefrontCollection(_ context.Context, collection *StorefrontCollection, section *HomepageSection) error {
	r.storefrontCollections[collection.ID] = collection
	r.homepageSections[section.ID] = section
	return nil
}
func (r *fakeRepository) FindStorefrontCollectionByID(_ context.Context, id string) (*StorefrontCollection, error) {
	value, ok := r.storefrontCollections[id]
	if !ok {
		return nil, ErrStorefrontCollectionNotFound
	}
	if section := r.homepageSectionForCollection(id); section != nil {
		value.Section = section
	}
	return value, nil
}
func (r *fakeRepository) FindPublicStorefrontCollectionBySlug(_ context.Context, slug string, at time.Time) (*StorefrontCollection, error) {
	for _, value := range r.storefrontCollections {
		if value.Slug == slug && value.Status == StorefrontCollectionStatusActive && (value.StartsAt == nil || !value.StartsAt.After(at)) && (value.EndsAt == nil || value.EndsAt.After(at)) {
			return value, nil
		}
	}
	return nil, ErrStorefrontCollectionNotFound
}
func (r *fakeRepository) ListStorefrontCollections(_ context.Context) ([]StorefrontCollection, error) {
	values := []StorefrontCollection{}
	for _, value := range r.storefrontCollections {
		if value.Status != StorefrontCollectionStatusArchived {
			values = append(values, *value)
		}
	}
	return values, nil
}
func (r *fakeRepository) UpdateStorefrontCollection(_ context.Context, value *StorefrontCollection) error {
	r.storefrontCollections[value.ID] = value
	return nil
}
func (r *fakeRepository) ArchiveStorefrontCollection(_ context.Context, id string) error {
	value, ok := r.storefrontCollections[id]
	if !ok {
		return ErrStorefrontCollectionNotFound
	}
	value.Status = StorefrontCollectionStatusArchived
	if section := r.homepageSectionForCollection(id); section != nil {
		section.Enabled = false
	}
	return nil
}
func (r *fakeRepository) ReplaceStorefrontCollectionProducts(_ context.Context, id string, products []StorefrontCollectionProduct) error {
	value, ok := r.storefrontCollections[id]
	if !ok {
		return ErrStorefrontCollectionNotFound
	}
	for i := range products {
		if product := r.products[products[i].ProductID]; product != nil {
			products[i].Product = *product
		}
	}
	value.Products = products
	return nil
}
func (r *fakeRepository) ListHomepageSections(_ context.Context) ([]HomepageSection, error) {
	values := []HomepageSection{}
	for _, value := range r.homepageSections {
		values = append(values, *value)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].SortOrder < values[j].SortOrder })
	return values, nil
}
func (r *fakeRepository) UpdateHomepageSection(_ context.Context, value *HomepageSection) error {
	r.homepageSections[value.ID] = value
	return nil
}
func (r *fakeRepository) ReorderHomepageSections(_ context.Context, ids []string) error {
	for index, id := range ids {
		value, ok := r.homepageSections[id]
		if !ok {
			return ErrHomepageSectionNotFound
		}
		value.SortOrder = index * 10
	}
	return nil
}
func (r *fakeRepository) homepageSectionForCollection(id string) *HomepageSection {
	for _, section := range r.homepageSections {
		if section.CollectionID != nil && *section.CollectionID == id {
			return section
		}
	}
	return nil
}

func (r *fakeRepository) ReplaceProductContentSections(_ context.Context, productID string, sections []ProductContentSection) error {
	r.contentSections[productID] = sections
	if product := r.products[productID]; product != nil {
		product.ContentSections = sections
	}
	return nil
}

func (r *fakeRepository) CreateProductContentSection(_ context.Context, section *ProductContentSection) error {
	if section.ID == "" {
		section.ID = fmt.Sprintf("section-%d", len(r.contentSections[section.ProductID])+1)
	}
	r.contentSections[section.ProductID] = append(r.contentSections[section.ProductID], *section)
	return nil
}
func (r *fakeRepository) FindProductContentSectionByID(_ context.Context, id string) (*ProductContentSection, error) {
	for productID := range r.contentSections {
		for i := range r.contentSections[productID] {
			if r.contentSections[productID][i].ID == id {
				return &r.contentSections[productID][i], nil
			}
		}
	}
	return nil, ErrProductContentSectionNotFound
}
func (r *fakeRepository) ListProductContentSections(_ context.Context, productID string) ([]ProductContentSection, error) {
	sections := append([]ProductContentSection(nil), r.contentSections[productID]...)
	sort.SliceStable(sections, func(i, j int) bool { return sections[i].SortOrder < sections[j].SortOrder })
	return sections, nil
}
func (r *fakeRepository) UpdateProductContentSection(_ context.Context, section *ProductContentSection) error {
	for i := range r.contentSections[section.ProductID] {
		if r.contentSections[section.ProductID][i].ID == section.ID {
			r.contentSections[section.ProductID][i] = *section
			return nil
		}
	}
	return ErrProductContentSectionNotFound
}
func (r *fakeRepository) ReorderProductContentSections(_ context.Context, productID string, ids []string) error {
	if len(ids) != len(r.contentSections[productID]) {
		return ErrInvalidProductContent
	}
	byID := map[string]ProductContentSection{}
	for _, section := range r.contentSections[productID] {
		byID[section.ID] = section
	}
	sections := make([]ProductContentSection, len(ids))
	for i, id := range ids {
		section, ok := byID[id]
		if !ok {
			return ErrInvalidProductContent
		}
		section.SortOrder = i
		sections[i] = section
	}
	r.contentSections[productID] = sections
	return nil
}
func (r *fakeRepository) DeleteProductContentSection(_ context.Context, id string) error {
	for productID, sections := range r.contentSections {
		for i := range sections {
			if sections[i].ID == id {
				r.contentSections[productID] = append(sections[:i], sections[i+1:]...)
				return nil
			}
		}
	}
	return ErrProductContentSectionNotFound
}

func (r *fakeRepository) CreateProductSpecification(_ context.Context, specification *ProductSpecification) error {
	for _, existing := range r.specifications[specification.ProductID] {
		if strings.EqualFold(strings.TrimSpace(existing.Label), strings.TrimSpace(specification.Label)) {
			return ErrDuplicateProductSpecification
		}
	}
	_ = specification.BeforeCreate(nil)
	r.specifications[specification.ProductID] = append(r.specifications[specification.ProductID], *specification)
	return nil
}

func (r *fakeRepository) FindProductSpecificationByID(_ context.Context, id string) (*ProductSpecification, error) {
	for productID := range r.specifications {
		for i := range r.specifications[productID] {
			if r.specifications[productID][i].ID == id {
				return &r.specifications[productID][i], nil
			}
		}
	}
	return nil, ErrProductSpecificationNotFound
}

func (r *fakeRepository) ListProductSpecifications(_ context.Context, productID string) ([]ProductSpecification, error) {
	values := append([]ProductSpecification(nil), r.specifications[productID]...)
	sort.SliceStable(values, func(i, j int) bool { return values[i].SortOrder < values[j].SortOrder })
	return values, nil
}

func (r *fakeRepository) UpdateProductSpecification(_ context.Context, specification *ProductSpecification) error {
	for productID := range r.specifications {
		for i := range r.specifications[productID] {
			current := r.specifications[productID][i]
			if current.ID != specification.ID && strings.EqualFold(strings.TrimSpace(current.Label), strings.TrimSpace(specification.Label)) {
				return ErrDuplicateProductSpecification
			}
			if current.ID == specification.ID {
				r.specifications[productID][i] = *specification
				return nil
			}
		}
	}
	return ErrProductSpecificationNotFound
}

func (r *fakeRepository) ReorderProductSpecifications(_ context.Context, productID string, ids []string) error {
	values := r.specifications[productID]
	if len(values) != len(ids) {
		return ErrInvalidProductSpecification
	}
	byID := make(map[string]ProductSpecification, len(values))
	for _, value := range values {
		byID[value.ID] = value
	}
	ordered := make([]ProductSpecification, len(ids))
	for i, id := range ids {
		value, ok := byID[id]
		if !ok {
			return ErrInvalidProductSpecification
		}
		value.SortOrder = i
		ordered[i] = value
		delete(byID, id)
	}
	if len(byID) != 0 {
		return ErrInvalidProductSpecification
	}
	r.specifications[productID] = ordered
	return nil
}

func (r *fakeRepository) DeleteProductSpecification(_ context.Context, id string) error {
	for productID, values := range r.specifications {
		for i := range values {
			if values[i].ID == id {
				r.specifications[productID] = append(values[:i], values[i+1:]...)
				return nil
			}
		}
	}
	return ErrProductSpecificationNotFound
}

func (r *fakeRepository) CreateProductSale(_ context.Context, sale *ProductSale) error {
	if sale.ID == "" {
		sale.ID = fmt.Sprintf("sale-%d", len(r.sales)+1)
	}
	r.sales[sale.ID] = sale
	return nil
}

func (r *fakeRepository) FindProductSaleByID(_ context.Context, id string) (*ProductSale, error) {
	sale, ok := r.sales[id]
	if !ok {
		return nil, ErrProductSaleNotFound
	}
	return sale, nil
}

func (r *fakeRepository) ListProductSales(_ context.Context, productID string) ([]ProductSale, error) {
	var sales []ProductSale
	for _, sale := range r.sales {
		if sale.ProductID == productID {
			sales = append(sales, *sale)
		}
	}
	return sales, nil
}

func (r *fakeRepository) UpdateProductSale(_ context.Context, sale *ProductSale) error {
	r.sales[sale.ID] = sale
	return nil
}
func (r *fakeRepository) DeleteProductSale(_ context.Context, id string) error {
	if _, ok := r.sales[id]; !ok {
		return ErrProductSaleNotFound
	}
	delete(r.sales, id)
	return nil
}

func (r *fakeRepository) CreateHeroSlide(_ context.Context, slide *HeroSlide) error {
	if slide.ID == "" {
		slide.ID = fmt.Sprintf("hero-%d", len(r.heroSlides)+1)
	}
	r.heroSlides[slide.ID] = slide
	return nil
}
func (r *fakeRepository) FindHeroSlideByID(_ context.Context, id string) (*HeroSlide, error) {
	slide, ok := r.heroSlides[id]
	if !ok || slide.DeletedAt != nil {
		return nil, ErrHeroSlideNotFound
	}
	return slide, nil
}
func (r *fakeRepository) ListHeroSlides(_ context.Context) ([]HeroSlide, error) {
	return r.listFakeHeroSlides(false), nil
}
func (r *fakeRepository) ListPublicHeroSlides(_ context.Context) ([]HeroSlide, error) {
	return r.listFakeHeroSlides(true), nil
}
func (r *fakeRepository) listFakeHeroSlides(activeOnly bool) []HeroSlide {
	var slides []HeroSlide
	for _, slide := range r.heroSlides {
		if slide.DeletedAt == nil && (!activeOnly || slide.Status == HeroSlideStatusActive) {
			slides = append(slides, *slide)
		}
	}
	sort.Slice(slides, func(i, j int) bool { return slides[i].SortOrder < slides[j].SortOrder })
	return slides
}
func (r *fakeRepository) UpdateHeroSlide(_ context.Context, slide *HeroSlide) error {
	r.heroSlides[slide.ID] = slide
	return nil
}
func (r *fakeRepository) ArchiveHeroSlide(_ context.Context, slide *HeroSlide) error {
	r.heroSlides[slide.ID] = slide
	return nil
}

func (r *fakeRepository) DB() *gorm.DB { return nil }

func (r *fakeRepository) WithTx(tx *gorm.DB) Repository { return r }

func (r *fakeRepository) CreateCategory(ctx context.Context, cat *Category) error {
	if cat.ID == "" {
		cat.ID = "cat-" + cat.Slug
	}
	for _, c := range r.categories {
		if c.Slug == cat.Slug {
			return ErrDuplicateSlug
		}
	}
	r.categories[cat.ID] = cat
	return nil
}

func (r *fakeRepository) FindCategoryByID(ctx context.Context, id string) (*Category, error) {
	cat, ok := r.categories[id]
	if !ok || cat.DeletedAt != nil {
		return nil, ErrCategoryNotFound
	}
	return cat, nil
}

func (r *fakeRepository) FindCategoryBySlug(ctx context.Context, slug string) (*Category, error) {
	for _, c := range r.categories {
		if c.Slug == slug && c.DeletedAt == nil {
			return c, nil
		}
	}
	return nil, ErrCategoryNotFound
}

func (r *fakeRepository) ListCategories(ctx context.Context) ([]Category, error) {
	var cats []Category
	for _, c := range r.categories {
		if c.DeletedAt != nil {
			continue
		}
		cats = append(cats, *c)
	}
	return cats, nil
}

func (r *fakeRepository) ListPublicCategories(ctx context.Context) ([]Category, error) {
	var cats []Category
	for _, c := range r.categories {
		if !r.categoryEffectivelyActive(c) {
			continue
		}
		cats = append(cats, *c)
	}
	return cats, nil
}

func (r *fakeRepository) categoryEffectivelyActive(category *Category) bool {
	visited := map[string]bool{}
	current := category
	for current != nil {
		if current.DeletedAt != nil || current.Status != CategoryStatusActive || visited[current.ID] {
			return false
		}
		visited[current.ID] = true
		if current.ParentCategoryID == nil {
			return true
		}
		current = r.categories[*current.ParentCategoryID]
	}
	return false
}

func (r *fakeRepository) UpdateCategory(ctx context.Context, cat *Category) error {
	for _, c := range r.categories {
		if c.ID != cat.ID && c.Slug == cat.Slug {
			return ErrDuplicateSlug
		}
	}
	r.categories[cat.ID] = cat
	return nil
}

func (r *fakeRepository) DeleteCategory(ctx context.Context, id string) error {
	cat, ok := r.categories[id]
	if !ok || cat.DeletedAt != nil {
		return ErrCategoryNotFound
	}
	now := time.Now()
	cat.Status = CategoryStatusInactive
	cat.DeletedAt = &now
	return nil
}

func (r *fakeRepository) HasProducts(ctx context.Context, categoryID string) (bool, error) {
	for _, p := range r.products {
		if p.CategoryID == categoryID && p.Status != ProductStatusArchived {
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeRepository) CreateProduct(ctx context.Context, p *Product) error {
	if p.ID == "" {
		p.ID = "prod-" + p.Slug
	}
	for _, pr := range r.products {
		if pr.Slug == p.Slug {
			return ErrDuplicateSlug
		}
	}
	r.products[p.ID] = p
	variant := &ProductVariant{ID: "default-" + p.ID, ProductID: p.ID, SKU: p.ProductCode + "-0001", CombinationKey: "default", Active: true}
	r.variants[variant.ID] = variant
	p.Variants = []ProductVariant{*variant}
	return nil
}

func (r *fakeRepository) FindProductByID(ctx context.Context, id string) (*Product, error) {
	p, ok := r.products[id]
	if !ok || p.Status == ProductStatusArchived {
		return nil, ErrProductNotFound
	}
	r.populateProductRelations(p)
	return p, nil
}

func (r *fakeRepository) FindProductBySlug(ctx context.Context, slug string) (*Product, error) {
	for _, p := range r.products {
		if p.Slug == slug && p.Status != ProductStatusArchived {
			r.populateProductRelations(p)
			return p, nil
		}
	}
	return nil, ErrProductNotFound
}

func (r *fakeRepository) FindPublicProductBySlug(ctx context.Context, slug string) (*Product, error) {
	for _, p := range r.products {
		if p.Slug == slug && p.Status == ProductStatusActive {
			r.populateProductRelations(p)
			return p, nil
		}
	}
	return nil, ErrProductNotFound
}

func (r *fakeRepository) ListProducts(ctx context.Context, filter ProductFilter) ([]Product, error) {
	var prods []Product
	for _, p := range r.products {
		if p.Status == ProductStatusArchived {
			continue
		}
		if filter.CategoryID != "" && p.CategoryID != filter.CategoryID {
			continue
		}
		if filter.Status != "" && p.Status != filter.Status {
			continue
		}
		r.populateProductRelations(p)
		prods = append(prods, *p)
	}
	return prods, nil
}

func (r *fakeRepository) ListPublicProducts(ctx context.Context, filter PublicProductFilter) (int64, []Product, error) {
	r.lastPublicProductFilter = filter
	var prods []Product
	for _, p := range r.products {
		if p.Status != ProductStatusActive {
			continue
		}
		if filter.CategorySlug != "" {
			cat, ok := r.categories[p.CategoryID]
			if !ok || cat.Slug != filter.CategorySlug || cat.DeletedAt != nil || cat.Status != CategoryStatusActive {
				continue
			}
		}
		if filter.Featured != nil && p.IsFeatured != *filter.Featured {
			continue
		}
		if filter.Search != "" {
			search := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(p.Name), search) && !strings.Contains(strings.ToLower(p.Description), search) {
				continue
			}
		}
		r.populateProductRelations(p)
		prods = append(prods, *p)
	}

	sort.Slice(prods, func(i, j int) bool {
		switch filter.Sort {
		case PublicProductSortNameAsc:
			return prods[i].Name < prods[j].Name
		case PublicProductSortNameDesc:
			return prods[i].Name > prods[j].Name
		case PublicProductSortPriceAsc:
			return prods[i].BasePrice < prods[j].BasePrice
		case PublicProductSortPriceDesc:
			return prods[i].BasePrice > prods[j].BasePrice
		default:
			return prods[i].CreatedAt.After(prods[j].CreatedAt)
		}
	})

	total := int64(len(prods))
	start := (filter.Page - 1) * filter.Limit
	if start >= len(prods) {
		return total, []Product{}, nil
	}
	end := start + filter.Limit
	if end > len(prods) {
		end = len(prods)
	}
	return total, prods[start:end], nil
}

func (r *fakeRepository) ListPublicProductsByIDs(_ context.Context, ids []string) ([]Product, error) {
	products := make([]Product, 0, len(ids))
	for _, id := range ids {
		if product := r.products[id]; product != nil && product.Status == ProductStatusActive && product.SellingMode == PublicProductSellingModeReadyStock {
			products = append(products, *product)
		}
	}
	return products, nil
}

func (r *fakeRepository) UpdateProduct(ctx context.Context, p *Product) error {
	for _, pr := range r.products {
		if pr.ID != p.ID && pr.Slug == p.Slug {
			return ErrDuplicateSlug
		}
	}
	r.products[p.ID] = p
	return nil
}

func (r *fakeRepository) SetProductSellingMode(_ context.Context, productID, mode string) error {
	product, ok := r.products[productID]
	if !ok {
		return ErrProductNotFound
	}
	product.SellingMode = mode
	return nil
}

func (r *fakeRepository) DeleteProduct(ctx context.Context, id string) error {
	p, ok := r.products[id]
	if !ok {
		return ErrProductNotFound
	}
	p.Status = ProductStatusArchived
	return nil
}

func (r *fakeRepository) CreateVariant(ctx context.Context, v *ProductVariant) error {
	if v.ID == "" {
		v.ID = "var-" + v.ProductID + "-" + v.CombinationKey
	}
	if !v.Active {
		v.Active = true
	}
	for _, vr := range r.variants {
		if vr.ProductID == v.ProductID && vr.CombinationKey == v.CombinationKey {
			return ErrDuplicateVariant
		}
	}
	r.variants[v.ID] = v
	return nil
}

func (r *fakeRepository) FindVariantByID(ctx context.Context, id string) (*ProductVariant, error) {
	v, ok := r.variants[id]
	if !ok {
		return nil, ErrVariantNotFound
	}
	return v, nil
}

func (r *fakeRepository) VariantIsSellable(ctx context.Context, id string) (bool, error) {
	v, err := r.FindVariantByID(ctx, id)
	if err != nil {
		return false, err
	}
	p, ok := r.products[v.ProductID]
	if !ok {
		return false, nil
	}
	cat, ok := r.categories[p.CategoryID]
	return ok && v.Active && p.Status == ProductStatusActive && r.categoryEffectivelyActive(cat), nil
}

func (r *fakeRepository) ListVariantsByProduct(ctx context.Context, productID string) ([]ProductVariant, error) {
	var vars []ProductVariant
	for _, v := range r.variants {
		if v.ProductID == productID {
			vars = append(vars, *v)
		}
	}
	return vars, nil
}

func (r *fakeRepository) UpdateVariant(ctx context.Context, v *ProductVariant) error {
	for _, vr := range r.variants {
		if vr.ID != v.ID && vr.ProductID == v.ProductID && vr.CombinationKey == v.CombinationKey {
			return ErrDuplicateVariant
		}
	}
	r.variants[v.ID] = v
	return nil
}

func (r *fakeRepository) UpdateProductVariantsShippingWeight(ctx context.Context, productID string, weight int) error {
	for _, variant := range r.variants {
		if variant.ProductID == productID {
			value := weight
			variant.ShippingWeightGrams = &value
		}
	}
	return nil
}

func (r *fakeRepository) ReserveStock(ctx context.Context, variantID string, quantity int) error {
	v, err := r.FindVariantByID(ctx, variantID)
	if err != nil || !v.Active || v.AvailableStock < quantity {
		return ErrInsufficientStock
	}
	v.AvailableStock -= quantity
	return nil
}

func (r *fakeRepository) ReleaseStock(ctx context.Context, variantID string, quantity int) error {
	v, err := r.FindVariantByID(ctx, variantID)
	if err != nil {
		return ErrInsufficientStock
	}
	v.AvailableStock += quantity
	return nil
}

func (r *fakeRepository) ConsumeReservedStock(ctx context.Context, variantID string, quantity int) error {
	_, err := r.FindVariantByID(ctx, variantID)
	if err != nil {
		return ErrInsufficientStock
	}
	return nil
}

func (r *fakeRepository) ConfigureProductOptions(ctx context.Context, productID string, options []ProductOption, combinations []VariantCombination, requireUnusedVariants bool) ([]ProductOption, []ProductVariant, error) {
	if requireUnusedVariants && r.usedProducts[productID] {
		return nil, nil, ErrProductOptionMigrationRequired
	}
	r.options[productID] = options
	product := r.products[productID]
	if product.ProductCode == "" {
		product.ProductCode = productCode(product.Name)
	}
	byKey := map[string]*ProductVariant{}
	for _, variant := range r.variants {
		if variant.ProductID == productID {
			byKey[variant.CombinationKey] = variant
		}
	}
	active := map[string]bool{}
	for i, combination := range combinations {
		active[combination.Key] = true
		variant := byKey[combination.Key]
		if variant == nil {
			variant = &ProductVariant{ID: "generated-" + combination.Key, ProductID: productID, SKU: product.ProductCode + "-" + fmt.Sprintf("%04d", len(byKey)+i+1), CombinationKey: combination.Key, Active: true}
			r.variants[variant.ID] = variant
		} else {
			variant.Active = true
		}
	}
	var variants []ProductVariant
	for _, variant := range r.variants {
		if variant.ProductID != productID {
			continue
		}
		if !active[variant.CombinationKey] {
			variant.Active = false
		}
		variants = append(variants, *variant)
	}
	return options, variants, nil
}

func (r *fakeRepository) ListProductOptions(ctx context.Context, productID string) ([]ProductOption, error) {
	return r.options[productID], nil
}

func (r *fakeRepository) ProductVariantsAreUsed(ctx context.Context, productID string) (bool, error) {
	return r.usedProducts[productID], nil
}

func (r *fakeRepository) DeleteVariant(ctx context.Context, id string) error {
	v, ok := r.variants[id]
	if !ok {
		return ErrVariantNotFound
	}
	v.Active = false
	return nil
}

func (r *fakeRepository) CreateProductImage(ctx context.Context, image *ProductImage) error {
	if image.ID == "" {
		image.ID = "img-" + image.ImageType + "-" + image.ObjectKey
	}
	for _, existing := range r.images {
		if existing.ObjectKey == image.ObjectKey {
			return ErrDuplicateImageObject
		}
	}
	r.images[image.ID] = image
	return nil
}

func (r *fakeRepository) CreateProductImageReplacingPrimary(ctx context.Context, image *ProductImage) error {
	if err := r.UnsetPrimaryProductImages(ctx, image.ProductID, ""); err != nil {
		return err
	}
	return r.CreateProductImage(ctx, image)
}

func (r *fakeRepository) FindProductImageByID(ctx context.Context, id string) (*ProductImage, error) {
	image, ok := r.images[id]
	if !ok {
		return nil, ErrProductImageNotFound
	}
	return image, nil
}

func (r *fakeRepository) ListProductImagesByProduct(ctx context.Context, productID string) ([]ProductImage, error) {
	var images []ProductImage
	for _, image := range r.images {
		if image.ProductID == productID {
			images = append(images, *image)
		}
	}
	return images, nil
}

func (r *fakeRepository) UpdateProductImage(ctx context.Context, image *ProductImage) error {
	for _, existing := range r.images {
		if existing.ID != image.ID && existing.ObjectKey == image.ObjectKey {
			return ErrDuplicateImageObject
		}
	}
	r.images[image.ID] = image
	return nil
}

func (r *fakeRepository) UpdateProductImageReplacingPrimary(ctx context.Context, image *ProductImage) error {
	if err := r.UnsetPrimaryProductImages(ctx, image.ProductID, image.ID); err != nil {
		return err
	}
	return r.UpdateProductImage(ctx, image)
}

func (r *fakeRepository) DeleteProductImage(ctx context.Context, id string) error {
	if _, ok := r.images[id]; !ok {
		return ErrProductImageNotFound
	}
	delete(r.images, id)
	return nil
}

func (r *fakeRepository) UnsetPrimaryProductImages(ctx context.Context, productID string, exceptImageID string) error {
	for _, image := range r.images {
		if image.ProductID == productID && image.ID != exceptImageID {
			image.IsPrimary = false
		}
	}
	return nil
}

func (r *fakeRepository) populateProductRelations(p *Product) {
	if category, ok := r.categories[p.CategoryID]; ok {
		copy := *category
		p.Category = &copy
		var reversed []Category
		parentID := copy.ParentCategoryID
		for parentID != nil {
			parent, found := r.categories[*parentID]
			if !found {
				break
			}
			reversed = append(reversed, *parent)
			parentID = parent.ParentCategoryID
		}
		p.CategoryAncestors = nil
		for i := len(reversed) - 1; i >= 0; i-- {
			p.CategoryAncestors = append(p.CategoryAncestors, reversed[i])
		}
	}
	var pVariants []ProductVariant
	for _, v := range r.variants {
		if v.ProductID == p.ID {
			pVariants = append(pVariants, *v)
		}
	}
	p.Variants = pVariants

	var pImages []ProductImage
	for _, image := range r.images {
		if image.ProductID == p.ID {
			pImages = append(pImages, *image)
		}
	}
	p.Images = pImages
}

func intPtr(v int) *int {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
}

func stringPtr(v string) *string {
	return &v
}

type fakeImageSigner struct{}

func (s fakeImageSigner) PresignImageUpload(ctx context.Context, objectKey string, contentType string, contentLength int64) (string, string, time.Time, error) {
	return "https://upload.example.com/" + objectKey, "https://cdn.example.com/" + objectKey, time.Now().Add(15 * time.Minute), nil
}

func createTestProduct(t *testing.T, svc Service) *ProductResponse {
	t.Helper()
	cat, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Gents"})
	if err != nil {
		t.Fatalf("unexpected category error: %v", err)
	}
	product, err := svc.CreateProduct(t.Context(), CreateProductRequest{
		CategoryID: cat.ID,
		Name:       "Classic Black T-Shirt",
		BasePrice:  intPtr(550),
	})
	if err != nil {
		t.Fatalf("unexpected product error: %v", err)
	}
	return product
}

// --- Tests ---

func TestCreateCategorySlugification(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	// Test slug auto-generation from name
	resp, err := svc.CreateCategory(context.Background(), CreateCategoryRequest{
		Name: "T-Shirts & Tops",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Slug != "t-shirts-tops" {
		t.Errorf("expected slug 't-shirts-tops', got '%s'", resp.Slug)
	}
}

func TestDeleteCategorySoftDeletesWithProducts(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	// Create Category
	cat, err := svc.CreateCategory(context.Background(), CreateCategoryRequest{
		Name: "Gents",
		Slug: "gents",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Create Product inside category
	_, err = svc.CreateProduct(context.Background(), CreateProductRequest{
		CategoryID:  cat.ID,
		Name:        "Classic Black T-Shirt",
		Slug:        "classic-black",
		BasePrice:   intPtr(550),
		Description: "A classic black tee",
	})
	if err != nil {
		t.Fatalf("unexpected error creating product: %v", err)
	}

	err = svc.DeleteCategory(context.Background(), cat.ID)
	if err != nil {
		t.Fatalf("unexpected error deleting category: %v", err)
	}

	stored := repo.categories[cat.ID]
	if stored.Status != CategoryStatusInactive {
		t.Errorf("expected category status inactive, got %s", stored.Status)
	}
	if stored.DeletedAt == nil {
		t.Error("expected category deleted_at to be set")
	}

	_, err = svc.GetCategory(context.Background(), cat.ID)
	if !errors.Is(err, ErrCategoryNotFound) {
		t.Errorf("expected ErrCategoryNotFound after soft delete, got %v", err)
	}
}

func TestCategoryHierarchyRejectsCycles(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	root, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Men"})
	if err != nil {
		t.Fatalf("create root category: %v", err)
	}
	child, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "T-Shirts", ParentCategoryID: &root.ID})
	if err != nil {
		t.Fatalf("create child category: %v", err)
	}
	if child.ParentCategoryID == nil || *child.ParentCategoryID != root.ID {
		t.Fatalf("expected parent %s, got %#v", root.ID, child.ParentCategoryID)
	}

	_, err = svc.UpdateCategory(t.Context(), root.ID, UpdateCategoryRequest{ParentCategoryID: OptionalString{Set: true, Value: child.ID}})
	if !errors.Is(err, ErrCategoryCycle) {
		t.Fatalf("expected category cycle error, got %v", err)
	}
}

func TestPublicCategoriesExcludeActiveDescendantsOfInactiveParent(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	root, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Men"})
	if err != nil {
		t.Fatalf("create root: %v", err)
	}
	child, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "T-Shirts", ParentCategoryID: &root.ID})
	if err != nil {
		t.Fatalf("create child: %v", err)
	}
	inactive := CategoryStatusInactive
	if _, err := svc.UpdateCategory(t.Context(), root.ID, UpdateCategoryRequest{Status: &inactive}); err != nil {
		t.Fatalf("deactivate root: %v", err)
	}
	categories, err := svc.ListPublicCategories(t.Context())
	if err != nil {
		t.Fatalf("list public categories: %v", err)
	}
	for _, category := range categories {
		if category.ID == child.ID {
			t.Fatalf("active child of inactive parent must be hidden")
		}
	}
}

func TestConfigureProductOptionsGeneratesVariantsAndPreservesMatchingSKU(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Apparel"})
	price := 55000
	product, err := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Graphic Shirt", BasePrice: &price})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}
	request := ConfigureProductOptionsRequest{Options: []ProductOptionInput{
		{Name: "Size", Values: []ProductOptionValueInput{{Label: "S"}, {Label: "M"}}},
		{Name: "Color", PresentationType: OptionPresentationColor, Values: []ProductOptionValueInput{{Label: "Black", SwatchHex: "#000000"}, {Label: "White", SwatchHex: "#ffffff"}}},
	}}
	configured, err := svc.ConfigureProductOptions(t.Context(), product.ID, request)
	if err != nil {
		t.Fatalf("configure options: %v", err)
	}
	activeVariants := 0
	firstSKU := ""
	for _, variant := range configured.Variants {
		if variant.Active {
			activeVariants++
			if firstSKU == "" {
				firstSKU = variant.SKU
			}
		}
	}
	if activeVariants != 4 {
		t.Fatalf("expected 4 active generated variants, got %d", activeVariants)
	}

	request.Options[0].Values = request.Options[0].Values[:1]
	reconfigured, err := svc.ConfigureProductOptions(t.Context(), product.ID, request)
	if err != nil {
		t.Fatalf("reconfigure options: %v", err)
	}
	found := false
	for _, variant := range reconfigured.Variants {
		if variant.SKU == firstSKU {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected matching generated variant to preserve SKU %q", firstSKU)
	}
}

func TestConfigureProductOptionsRejectsInvalidPresentationMetadata(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Options"})
	price := 55000
	product, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Option Product", BasePrice: &price})

	tests := []ConfigureProductOptionsRequest{
		{Options: []ProductOptionInput{{Name: "Color", PresentationType: OptionPresentationColor, Values: []ProductOptionValueInput{{Label: "Blue", SwatchHex: "blue"}}}}},
		{Options: []ProductOptionInput{{Name: "Material", PresentationType: OptionPresentationImage, Values: []ProductOptionValueInput{{Label: "Cotton", ImageURL: "javascript:alert(1)"}}}}},
	}
	for _, request := range tests {
		if _, err := svc.ConfigureProductOptions(t.Context(), product.ID, request); !errors.Is(err, ErrInvalidOptionValue) {
			t.Fatalf("expected invalid presentation metadata error, got %v", err)
		}
	}
}

func TestConfigureProductOptionsClearsMetadataNotUsedByPresentation(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Metadata"})
	price := 55000
	product, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Metadata Product", BasePrice: &price})

	configured, err := svc.ConfigureProductOptions(t.Context(), product.ID, ConfigureProductOptionsRequest{Options: []ProductOptionInput{{Name: "Size", PresentationType: OptionPresentationText, Values: []ProductOptionValueInput{{Label: "M", SwatchHex: "#000000", ImageURL: "https://example.test/stale.png"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	value := configured.Options[0].Values[0]
	if value.SwatchHex != "" || value.ImageURL != "" {
		t.Fatalf("expected unused metadata to be cleared, got swatch=%q image=%q", value.SwatchHex, value.ImageURL)
	}
}

func TestConfigureProductOptionsBlocksAxisChangesAfterVariantUse(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Used Options"})
	price := 55000
	product, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Used Product", BasePrice: &price})
	original := ConfigureProductOptionsRequest{Options: []ProductOptionInput{{Name: "Size", Values: []ProductOptionValueInput{{Label: "M"}, {Label: "L"}}}}}
	if _, err := svc.ConfigureProductOptions(t.Context(), product.ID, original); err != nil {
		t.Fatal(err)
	}
	repo.usedProducts[product.ID] = true

	changedAxis := ConfigureProductOptionsRequest{Options: []ProductOptionInput{{Name: "Fit", Values: []ProductOptionValueInput{{Label: "M"}}}}}
	if _, err := svc.ConfigureProductOptions(t.Context(), product.ID, changedAxis); !errors.Is(err, ErrProductOptionMigrationRequired) {
		t.Fatalf("expected migration-required error, got %v", err)
	}
	original.Options[0].Values = append(original.Options[0].Values, ProductOptionValueInput{Label: "XL"})
	if _, err := svc.ConfigureProductOptions(t.Context(), product.ID, original); err != nil {
		t.Fatalf("expected value expansion on stable axis to remain allowed, got %v", err)
	}
}

func TestConfigureProductOptionsRejectsForeignOptionAndValueIDs(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Ownership"})
	price := 55000
	first, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "First Product", BasePrice: &price})
	second, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Second Product", BasePrice: &price})
	configured, err := svc.ConfigureProductOptions(t.Context(), first.ID, ConfigureProductOptionsRequest{Options: []ProductOptionInput{{Name: "Size", Values: []ProductOptionValueInput{{Label: "M"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	foreignOption := configured.Options[0]

	_, err = svc.ConfigureProductOptions(t.Context(), second.ID, ConfigureProductOptionsRequest{Options: []ProductOptionInput{{ID: foreignOption.ID, Name: "Size", Values: []ProductOptionValueInput{{Label: "L"}}}}})
	if !errors.Is(err, ErrInvalidProductOption) {
		t.Fatalf("expected foreign option ID rejection, got %v", err)
	}
	_, err = svc.ConfigureProductOptions(t.Context(), second.ID, ConfigureProductOptionsRequest{Options: []ProductOptionInput{{Name: "Size", Values: []ProductOptionValueInput{{ID: foreignOption.Values[0].ID, Label: "M"}}}}})
	if !errors.Is(err, ErrInvalidOptionValue) {
		t.Fatalf("expected foreign value ID rejection, got %v", err)
	}
}

func TestProductActivationRequiresCategoryVariantAndPrimaryImage(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Apparel"})
	price := 55000
	product, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Ready Shirt", BasePrice: &price})
	active := ProductStatusActive
	if _, err := svc.UpdateProduct(t.Context(), product.ID, UpdateProductRequest{Status: &active}); !errors.Is(err, ErrProductNotActivatable) {
		t.Fatalf("expected incomplete product activation to fail, got %v", err)
	}
	if _, err := svc.CreateProductImage(t.Context(), product.ID, CreateProductImageRequest{ObjectKey: "products/" + product.ID + "/main.webp", URL: "https://example.test/main.webp", ImageType: ProductImageTypeMockup, IsPrimary: true}); err != nil {
		t.Fatalf("create image: %v", err)
	}
	updated, err := svc.UpdateProduct(t.Context(), product.ID, UpdateProductRequest{Status: &active})
	if err != nil {
		t.Fatalf("activate complete product: %v", err)
	}
	if updated.Status != ProductStatusActive {
		t.Fatalf("expected active, got %s", updated.Status)
	}
}

func TestUpdateVariantMerchandisingOnlyChangesPriceAndAvailability(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Merchandising"})
	price := 55000
	product, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Generic Product", BasePrice: &price})
	variants, err := svc.ListVariants(t.Context(), product.ID)
	if err != nil || len(variants) != 1 {
		t.Fatalf("expected default variant, variants=%d err=%v", len(variants), err)
	}
	override := OptionalInt{Set: true, Valid: true, Value: 60000}
	inactive := false
	updated, err := svc.UpdateVariantMerchandising(t.Context(), variants[0].ID, UpdateVariantMerchandisingRequest{PriceOverride: override, Active: &inactive})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ResolvedPrice != 60000 || updated.Active || updated.SKU != variants[0].SKU {
		t.Fatalf("unexpected merchandising update: %#v", updated)
	}
	clear := OptionalInt{Set: true, Valid: false}
	updated, err = svc.UpdateVariantMerchandising(t.Context(), variants[0].ID, UpdateVariantMerchandisingRequest{PriceOverride: clear})
	if err != nil || updated.ResolvedPrice != price {
		t.Fatalf("expected inherited base price, response=%#v err=%v", updated, err)
	}
}

func TestCreateProductInvalidPrice(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	cat, _ := svc.CreateCategory(context.Background(), CreateCategoryRequest{
		Name: "Gents",
	})

	_, err := svc.CreateProduct(context.Background(), CreateProductRequest{
		CategoryID: cat.ID,
		Name:       "Classic Black T-Shirt",
		BasePrice:  intPtr(-100),
	})

	if !errors.Is(err, ErrInvalidPrice) {
		t.Errorf("expected ErrInvalidPrice, got %v", err)
	}
}

func TestVariantPriceResolution(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	cat, _ := svc.CreateCategory(context.Background(), CreateCategoryRequest{Name: "Gents"})
	p, _ := svc.CreateProduct(context.Background(), CreateProductRequest{
		CategoryID: cat.ID,
		Name:       "Test Tee",
		BasePrice:  intPtr(500),
	})

	variants, err := svc.ListVariants(context.Background(), p.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if variants[0].ResolvedPrice != 500 {
		t.Errorf("expected inherited price 500, got %d", variants[0].ResolvedPrice)
	}
	v2, err := svc.UpdateVariantMerchandising(context.Background(), variants[0].ID, UpdateVariantMerchandisingRequest{PriceOverride: OptionalInt{Set: true, Valid: true, Value: 550}})
	if err != nil || v2.ResolvedPrice != 550 {
		t.Fatalf("expected override price 550, response=%#v err=%v", v2, err)
	}
}

func TestUpdateVariantMerchandisingCanReactivateVariant(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	cat, _ := svc.CreateCategory(context.Background(), CreateCategoryRequest{Name: "Gents"})
	p, _ := svc.CreateProduct(context.Background(), CreateProductRequest{
		CategoryID: cat.ID,
		Name:       "Test Tee",
		BasePrice:  intPtr(500),
	})
	variants, _ := svc.ListVariants(context.Background(), p.ID)
	v := variants[0]
	repo.variants[v.ID].Active = false
	updated, err := svc.UpdateVariantMerchandising(context.Background(), v.ID, UpdateVariantMerchandisingRequest{Active: boolPtr(true)})
	if err != nil {
		t.Fatalf("unexpected error reactivating variant: %v", err)
	}
	if !updated.Active {
		t.Error("expected variant response to be active")
	}
}

func TestUpdateProductVariantsShippingWeightAppliesToEveryVariant(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Bulk Weight"})
	price := 50000
	product, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Weighted Tee", BasePrice: &price})
	_, err := svc.ConfigureProductOptions(t.Context(), product.ID, ConfigureProductOptionsRequest{Options: []ProductOptionInput{{Name: "Size", Values: []ProductOptionValueInput{{Label: "M"}, {Label: "L"}}}}})
	if err != nil {
		t.Fatal(err)
	}

	err = svc.UpdateProductVariantsShippingWeight(t.Context(), product.ID, UpdateProductVariantsShippingWeightRequest{ShippingWeightGrams: 650})
	if err != nil {
		t.Fatalf("UpdateProductVariantsShippingWeight() error = %v", err)
	}
	variants, _ := svc.ListVariants(t.Context(), product.ID)
	for _, variant := range variants {
		if *repo.variants[variant.ID].ShippingWeightGrams != 650 {
			t.Fatalf("variant %s weight was not updated", variant.ID)
		}
	}
}

func TestSetProductSellingModeAllowsOnlyAdminControlledModes(t *testing.T) {
	repo := newFakeRepository()
	product := &Product{ID: "product-mode", Name: "Mode Product", Status: ProductStatusActive, SellingMode: "unavailable"}
	repo.products[product.ID] = product
	svc := NewService(repo)

	updated, err := svc.SetProductSellingMode(t.Context(), product.ID, "ready_stock")
	if err != nil || updated.SellingMode != "ready_stock" {
		t.Fatalf("publish ready stock: response=%#v err=%v", updated, err)
	}
	if _, err := svc.SetProductSellingMode(t.Context(), product.ID, "preorder"); !errors.Is(err, ErrInvalidSellingMode) {
		t.Fatalf("preorder must remain drop-lifecycle controlled, got %v", err)
	}
}

func TestUpdateProductVariantsShippingWeightRejectsNonPositiveWeight(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Bulk Weight"})
	price := 50000
	product, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Weighted Tee", BasePrice: &price})

	if err := svc.UpdateProductVariantsShippingWeight(t.Context(), product.ID, UpdateProductVariantsShippingWeightRequest{}); !errors.Is(err, ErrInvalidShippingWeight) {
		t.Fatalf("expected ErrInvalidShippingWeight, got %v", err)
	}
}

func TestCreateProductImageMakesFirstImagePrimary(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	product := createTestProduct(t, svc)

	image, err := svc.CreateProductImage(t.Context(), product.ID, CreateProductImageRequest{
		ObjectKey: "products/" + product.ID + "/first.webp",
		URL:       "https://cdn.example.com/products/" + product.ID + "/first.webp",
		ImageType: ProductImageTypeMockup,
	})
	if err != nil {
		t.Fatalf("unexpected image error: %v", err)
	}
	if !image.IsPrimary {
		t.Error("expected first image to become primary automatically")
	}
}

func TestActiveProductCannotLoseItsPrimaryImage(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Protected Images"})
	price := 50000
	product, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Protected Product", BasePrice: &price})
	image, err := svc.CreateProductImage(t.Context(), product.ID, CreateProductImageRequest{ObjectKey: "products/" + product.ID + "/primary.webp", URL: "https://example.test/primary.webp", ImageType: ProductImageTypeMockup, IsPrimary: true})
	if err != nil {
		t.Fatal(err)
	}
	active := ProductStatusActive
	if _, err := svc.UpdateProduct(t.Context(), product.ID, UpdateProductRequest{Status: &active}); err != nil {
		t.Fatal(err)
	}
	primary := false
	if _, err := svc.UpdateProductImage(t.Context(), image.ID, UpdateProductImageRequest{IsPrimary: &primary}); !errors.Is(err, ErrProductNotActivatable) {
		t.Fatalf("expected primary unset protection, got %v", err)
	}
	if err := svc.DeleteProductImage(t.Context(), image.ID); !errors.Is(err, ErrProductNotActivatable) {
		t.Fatalf("expected primary delete protection, got %v", err)
	}
	inactiveCategory, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Inactive Destination"})
	inactive := CategoryStatusInactive
	if _, err := svc.UpdateCategory(t.Context(), inactiveCategory.ID, UpdateCategoryRequest{Status: &inactive}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateProduct(t.Context(), product.ID, UpdateProductRequest{CategoryID: &inactiveCategory.ID}); !errors.Is(err, ErrProductNotActivatable) {
		t.Fatalf("expected active-product category invariant, got %v", err)
	}
}

func TestCreateProductImagePrimaryUnsetsPreviousPrimary(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	product := createTestProduct(t, svc)

	first, err := svc.CreateProductImage(t.Context(), product.ID, CreateProductImageRequest{
		ObjectKey: "products/" + product.ID + "/first.webp",
		URL:       "https://cdn.example.com/products/" + product.ID + "/first.webp",
		ImageType: ProductImageTypeMockup,
	})
	if err != nil {
		t.Fatalf("unexpected first image error: %v", err)
	}
	second, err := svc.CreateProductImage(t.Context(), product.ID, CreateProductImageRequest{
		ObjectKey: "products/" + product.ID + "/second.webp",
		URL:       "https://cdn.example.com/products/" + product.ID + "/second.webp",
		ImageType: ProductImageTypeFlatlay,
		IsPrimary: true,
	})
	if err != nil {
		t.Fatalf("unexpected second image error: %v", err)
	}

	if repo.images[first.ID].IsPrimary {
		t.Error("expected first image to no longer be primary")
	}
	if !repo.images[second.ID].IsPrimary {
		t.Error("expected second image to be primary")
	}
}

func TestCreateProductImageRejectsObjectKeyForDifferentProduct(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	product := createTestProduct(t, svc)

	_, err := svc.CreateProductImage(t.Context(), product.ID, CreateProductImageRequest{
		ObjectKey: "products/other-product/image.webp",
		URL:       "https://cdn.example.com/products/other-product/image.webp",
		ImageType: ProductImageTypeMockup,
	})
	if !errors.Is(err, ErrInvalidImageObjectKey) {
		t.Fatalf("expected ErrInvalidImageObjectKey, got %v", err)
	}
}

func TestCreateImageUploadURLValidatesContentTypeAndLength(t *testing.T) {
	repo := newFakeRepository()
	svc := NewServiceWithImageSigner(repo, fakeImageSigner{})
	product := createTestProduct(t, svc)

	resp, err := svc.CreateImageUploadURL(t.Context(), product.ID, CreateImageUploadURLRequest{
		Filename:      "shirt.webp",
		ContentType:   ProductImageContentTypeWebP,
		ContentLength: 128000,
	})
	if err != nil {
		t.Fatalf("unexpected upload url error: %v", err)
	}
	if !strings.HasPrefix(resp.ObjectKey, "products/"+product.ID+"/") {
		t.Fatalf("expected product-scoped object key, got %s", resp.ObjectKey)
	}
	if !strings.HasSuffix(resp.ObjectKey, ".webp") {
		t.Fatalf("expected webp object key, got %s", resp.ObjectKey)
	}

	_, err = svc.CreateImageUploadURL(t.Context(), product.ID, CreateImageUploadURLRequest{
		ContentType:   "image/svg+xml",
		ContentLength: 1000,
	})
	if !errors.Is(err, ErrInvalidImageContentType) {
		t.Fatalf("expected ErrInvalidImageContentType, got %v", err)
	}

	_, err = svc.CreateImageUploadURL(t.Context(), product.ID, CreateImageUploadURLRequest{
		ContentType:   ProductImageContentTypePNG,
		ContentLength: MaxProductImageUploadBytes + 1,
	})
	if !errors.Is(err, ErrInvalidImageContentLength) {
		t.Fatalf("expected ErrInvalidImageContentLength, got %v", err)
	}
}

func TestProductContentAndScheduledSalesAreManagedThroughCatalog(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Offers"})
	product, err := svc.CreateProduct(t.Context(), CreateProductRequest{
		CategoryID: category.ID, Name: "Sale Tee", BasePrice: intPtr(150000),
		ShortDescription: "Everyday heavyweight tee",
		ContentSections:  []ProductContentSectionInput{{SectionType: "care", Title: "Care", Body: "Wash cold", SortOrder: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if product.ShortDescription == "" || len(product.ContentSections) != 1 {
		t.Fatalf("rich product content was not retained: %#v", product)
	}

	startsAt := time.Now().UTC().Add(time.Hour)
	endsAt := startsAt.Add(24 * time.Hour)
	sale, err := svc.CreateProductSale(t.Context(), ProductSaleRequest{ProductID: product.ID, SalePrice: 120000, Label: "Special", StartsAt: startsAt, EndsAt: endsAt, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if sale.SalePrice != 120000 {
		t.Fatalf("unexpected sale: %#v", sale)
	}

	_, err = svc.CreateProductSale(t.Context(), ProductSaleRequest{ProductID: product.ID, SalePrice: 110000, StartsAt: startsAt.Add(time.Hour), EndsAt: endsAt.Add(time.Hour), Active: true})
	if !errors.Is(err, ErrOverlappingProductSale) {
		t.Fatalf("expected overlap rejection, got %v", err)
	}

	_, err = svc.CreateProductSale(t.Context(), ProductSaleRequest{ProductID: product.ID, SalePrice: 120000, StartsAt: endsAt, EndsAt: startsAt, Active: true})
	if !errors.Is(err, ErrInvalidProductSale) {
		t.Fatalf("expected invalid window rejection, got %v", err)
	}

	inactive, err := svc.CreateProductSale(t.Context(), ProductSaleRequest{ProductID: product.ID, SalePrice: 110000, StartsAt: startsAt, EndsAt: endsAt, Active: false})
	if err != nil || inactive.Active {
		t.Fatalf("inactive overlapping sale should be allowed: %#v err=%v", inactive, err)
	}

	updated, err := svc.UpdateProductSale(t.Context(), sale.ID, ProductSaleRequest{ProductID: product.ID, SalePrice: 115000, Label: "Updated", StartsAt: startsAt, EndsAt: endsAt, Active: true})
	if err != nil || updated.SalePrice != 115000 {
		t.Fatalf("sale should exclude itself from overlap validation: %#v err=%v", updated, err)
	}
}

func TestProductSaleRejectsVariantOwnedByAnotherProduct(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Ownership"})
	first, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "First", BasePrice: intPtr(100000)})
	second, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Second", BasePrice: intPtr(100000)})
	variantID := repo.products[second.ID].Variants[0].ID
	startsAt := time.Now().UTC().Add(time.Hour)
	_, err := svc.CreateProductSale(t.Context(), ProductSaleRequest{ProductID: first.ID, VariantID: &variantID, SalePrice: 90000, StartsAt: startsAt, EndsAt: startsAt.Add(time.Hour), Active: true})
	if !errors.Is(err, ErrInvalidProductSale) {
		t.Fatalf("expected cross-product variant rejection, got %v", err)
	}
}

func TestProductContentSectionsHaveDedicatedLifecycleAndReordering(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Details"})
	product, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Detailed Tee", BasePrice: intPtr(100000)})

	care, err := svc.CreateProductContentSection(t.Context(), product.ID, ProductContentSectionInput{SectionType: "care", Title: "Care", Body: "Wash cold", SortOrder: 1})
	if err != nil {
		t.Fatal(err)
	}
	materials, err := svc.CreateProductContentSection(t.Context(), product.ID, ProductContentSectionInput{SectionType: "materials", Title: "Materials", Body: "100% cotton", SortOrder: 0})
	if err != nil {
		t.Fatal(err)
	}

	sections, err := svc.ListProductContentSections(t.Context(), product.ID)
	if err != nil || len(sections) != 2 || sections[0].ID != materials.ID {
		t.Fatalf("unexpected ordered sections: %#v err=%v", sections, err)
	}

	updated, err := svc.UpdateProductContentSection(t.Context(), care.ID, UpdateProductContentSectionRequest{SectionType: "care", Title: "Garment care", Body: "Machine wash cold"})
	if err != nil || updated.Title != "Garment care" {
		t.Fatalf("unexpected update: %#v err=%v", updated, err)
	}

	sections, err = svc.ReorderProductContentSections(t.Context(), product.ID, ReorderProductContentSectionsRequest{SectionIDs: []string{care.ID, materials.ID}})
	if err != nil || sections[0].ID != care.ID || sections[0].SortOrder != 0 || sections[1].SortOrder != 1 {
		t.Fatalf("unexpected reorder: %#v err=%v", sections, err)
	}
	if _, err := svc.ReorderProductContentSections(t.Context(), product.ID, ReorderProductContentSectionsRequest{SectionIDs: []string{care.ID}}); !errors.Is(err, ErrInvalidProductContent) {
		t.Fatalf("expected partial reorder rejection, got %v", err)
	}
	if _, err := svc.ReorderProductContentSections(t.Context(), product.ID, ReorderProductContentSectionsRequest{SectionIDs: []string{care.ID, care.ID}}); !errors.Is(err, ErrInvalidProductContent) {
		t.Fatalf("expected duplicate reorder rejection, got %v", err)
	}
	other, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Other Tee", BasePrice: intPtr(100000)})
	otherSection, _ := svc.CreateProductContentSection(t.Context(), other.ID, ProductContentSectionInput{SectionType: "care", Title: "Other", Body: "Other", SortOrder: 0})
	if _, err := svc.ReorderProductContentSections(t.Context(), product.ID, ReorderProductContentSectionsRequest{SectionIDs: []string{care.ID, otherSection.ID}}); !errors.Is(err, ErrInvalidProductContent) {
		t.Fatalf("expected cross-product reorder rejection, got %v", err)
	}

	if err := svc.DeleteProductContentSection(t.Context(), materials.ID); err != nil {
		t.Fatal(err)
	}
	sections, _ = svc.ListProductContentSections(t.Context(), product.ID)
	if len(sections) != 1 || sections[0].ID != care.ID {
		t.Fatalf("unexpected sections after delete: %#v", sections)
	}
	empty, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Empty Tee", BasePrice: intPtr(100000)})
	sections, err = svc.ReorderProductContentSections(t.Context(), empty.ID, ReorderProductContentSectionsRequest{SectionIDs: []string{}})
	if err != nil || len(sections) != 0 {
		t.Fatalf("empty exact-set reorder should succeed: %#v err=%v", sections, err)
	}
}
