package catalog

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	StorefrontCollectionStatusDraft    = "draft"
	StorefrontCollectionStatusActive   = "active"
	StorefrontCollectionStatusArchived = "archived"
	HomepageSectionKindCollection      = "curated_collection"
)

type StorefrontCollection struct {
	ID          string                        `gorm:"type:uuid;primaryKey"`
	Name        string                        `gorm:"type:text;not null"`
	Slug        string                        `gorm:"type:text;not null;uniqueIndex"`
	Description string                        `gorm:"type:text;not null;default:''"`
	Status      string                        `gorm:"type:text;not null;default:draft"`
	StartsAt    *time.Time                    `json:"starts_at,omitempty"`
	EndsAt      *time.Time                    `json:"ends_at,omitempty"`
	PublishedAt *time.Time                    `json:"published_at,omitempty"`
	CreatedAt   time.Time                     `json:"created_at"`
	UpdatedAt   time.Time                     `json:"updated_at"`
	Products    []StorefrontCollectionProduct `gorm:"foreignKey:CollectionID"`
	Section     *HomepageSection              `gorm:"foreignKey:CollectionID"`
}

func (StorefrontCollection) TableName() string { return "storefront_collections" }
func (c *StorefrontCollection) BeforeCreate(*gorm.DB) error {
	if c.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		c.ID = id.String()
	}
	if c.Status == "" {
		c.Status = StorefrontCollectionStatusDraft
	}
	return nil
}

type StorefrontCollectionProduct struct {
	CollectionID string `gorm:"type:uuid;primaryKey"`
	ProductID    string `gorm:"type:uuid;primaryKey"`
	SortOrder    int    `gorm:"not null;default:0"`
	CreatedAt    time.Time
	Product      Product `gorm:"foreignKey:ProductID"`
}

func (StorefrontCollectionProduct) TableName() string { return "storefront_collection_products" }

type HomepageSection struct {
	ID           string    `gorm:"type:uuid;primaryKey" json:"id"`
	Kind         string    `gorm:"type:text;not null" json:"kind"`
	CollectionID *string   `gorm:"type:uuid" json:"collection_id,omitempty"`
	Title        string    `gorm:"type:text;not null" json:"title"`
	Description  string    `gorm:"type:text;not null;default:''" json:"description"`
	ActionLabel  string    `gorm:"type:text;not null;default:''" json:"action_label"`
	Enabled      bool      `gorm:"not null;default:true" json:"enabled"`
	SortOrder    int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (HomepageSection) TableName() string { return "homepage_sections" }
func (s *HomepageSection) BeforeCreate(*gorm.DB) error {
	if s.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		s.ID = id.String()
	}
	return nil
}

type StorefrontCollectionRequest struct {
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
}

type CollectionProductInput struct {
	ProductID string `json:"product_id"`
	SortOrder int    `json:"sort_order"`
}
type ReplaceStorefrontCollectionProductsRequest struct {
	Products []CollectionProductInput `json:"products"`
}
type UpdateHomepageSectionRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	ActionLabel string `json:"action_label"`
	Enabled     bool   `json:"enabled"`
}
type ReorderHomepageSectionsRequest struct {
	SectionIDs []string `json:"section_ids"`
}

type StorefrontCollectionProductResponse struct {
	ProductID string          `json:"product_id"`
	SortOrder int             `json:"sort_order"`
	Product   ProductResponse `json:"product"`
}
type StorefrontCollectionResponse struct {
	ID          string                                `json:"id"`
	Name        string                                `json:"name"`
	Slug        string                                `json:"slug"`
	Description string                                `json:"description"`
	Status      string                                `json:"status"`
	StartsAt    *time.Time                            `json:"starts_at,omitempty"`
	EndsAt      *time.Time                            `json:"ends_at,omitempty"`
	CreatedAt   time.Time                             `json:"created_at"`
	UpdatedAt   time.Time                             `json:"updated_at"`
	Products    []StorefrontCollectionProductResponse `json:"products"`
	SectionID   string                                `json:"section_id,omitempty"`
}
type PublicStorefrontCollectionResponse struct {
	ID          string                  `json:"id"`
	Name        string                  `json:"name"`
	Slug        string                  `json:"slug"`
	Description string                  `json:"description"`
	Products    []PublicProductResponse `json:"products"`
}
type HomepageSectionResponse = HomepageSection
type PublicHomepageSectionResponse struct {
	ID          string                              `json:"id"`
	Kind        string                              `json:"kind"`
	Title       string                              `json:"title"`
	Description string                              `json:"description"`
	ActionLabel string                              `json:"action_label"`
	SortOrder   int                                 `json:"sort_order"`
	Collection  *PublicStorefrontCollectionResponse `json:"collection,omitempty"`
	Products    []PublicProductResponse             `json:"products,omitempty"`
}
type PublicHomepageResponse struct {
	HeroSlides []PublicHeroSlideResponse       `json:"hero_slides"`
	Categories []PublicCategoryResponse        `json:"categories"`
	Sections   []PublicHomepageSectionResponse `json:"sections"`
}

func validCollectionStatus(status string) bool {
	return status == StorefrontCollectionStatusDraft || status == StorefrontCollectionStatusActive || status == StorefrontCollectionStatusArchived
}
func validateCollectionRequest(req StorefrontCollectionRequest) error {
	if strings.TrimSpace(req.Name) == "" || sanitizeSlug(req.Slug) == "" || !validCollectionStatus(req.Status) {
		return ErrInvalidStorefrontCollection
	}
	if req.StartsAt != nil && req.EndsAt != nil && !req.EndsAt.After(*req.StartsAt) {
		return ErrInvalidStorefrontCollection
	}
	return nil
}

func (r *SQLRepository) CreateStorefrontCollection(ctx context.Context, collection *StorefrontCollection, section *HomepageSection) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(collection).Error; err != nil {
			return err
		}
		return tx.Create(section).Error
	})
}
func collectionPreload(db *gorm.DB) *gorm.DB {
	return db.Preload("Products", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, created_at asc") }).Preload("Products.Product", func(tx *gorm.DB) *gorm.DB { return preloadProductRelations(tx) }).Preload("Section")
}
func (r *SQLRepository) FindStorefrontCollectionByID(ctx context.Context, id string) (*StorefrontCollection, error) {
	var value StorefrontCollection
	if err := collectionPreload(r.db.WithContext(ctx)).First(&value, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStorefrontCollectionNotFound
		}
		return nil, err
	}
	if err := hydrateCollectionProducts(r.db.WithContext(ctx), []StorefrontCollection{value}); err != nil {
		return nil, err
	}
	return &value, nil
}
func (r *SQLRepository) FindPublicStorefrontCollectionBySlug(ctx context.Context, slug string, at time.Time) (*StorefrontCollection, error) {
	var value StorefrontCollection
	q := collectionPreload(r.db.WithContext(ctx)).Where("slug = ? AND status = ? AND (starts_at IS NULL OR starts_at <= ?) AND (ends_at IS NULL OR ends_at > ?)", slug, StorefrontCollectionStatusActive, at, at)
	if err := q.First(&value).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStorefrontCollectionNotFound
		}
		return nil, err
	}
	if err := hydrateCollectionProducts(r.db.WithContext(ctx), []StorefrontCollection{value}); err != nil {
		return nil, err
	}
	return &value, nil
}
func (r *SQLRepository) ListStorefrontCollections(ctx context.Context) ([]StorefrontCollection, error) {
	var values []StorefrontCollection
	err := collectionPreload(r.db.WithContext(ctx)).Where("status <> ?", StorefrontCollectionStatusArchived).Order("created_at desc").Find(&values).Error
	if err == nil {
		err = hydrateCollectionProducts(r.db.WithContext(ctx), values)
	}
	return values, err
}

func hydrateCollectionProducts(db *gorm.DB, collections []StorefrontCollection) error {
	products := make([]Product, 0)
	positions := make([][2]int, 0)
	for collectionIndex := range collections {
		for productIndex := range collections[collectionIndex].Products {
			products = append(products, collections[collectionIndex].Products[productIndex].Product)
			positions = append(positions, [2]int{collectionIndex, productIndex})
		}
	}
	if err := hydrateInventoryBalances(db, products); err != nil {
		return err
	}
	for index, position := range positions {
		collections[position[0]].Products[position[1]].Product = products[index]
	}
	return nil
}
func (r *SQLRepository) UpdateStorefrontCollection(ctx context.Context, value *StorefrontCollection) error {
	return r.db.WithContext(ctx).Save(value).Error
}
func (r *SQLRepository) ArchiveStorefrontCollection(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if result := tx.Model(&StorefrontCollection{}).Where("id = ?", id).Update("status", StorefrontCollectionStatusArchived); result.Error != nil {
			return result.Error
		} else if result.RowsAffected != 1 {
			return ErrStorefrontCollectionNotFound
		}
		return tx.Model(&HomepageSection{}).Where("collection_id = ?", id).Update("enabled", false).Error
	})
}
func (r *SQLRepository) ReplaceStorefrontCollectionProducts(ctx context.Context, id string, products []StorefrontCollectionProduct) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("collection_id = ?", id).Delete(&StorefrontCollectionProduct{}).Error; err != nil {
			return err
		}
		if len(products) == 0 {
			return nil
		}
		return tx.Create(&products).Error
	})
}
func (r *SQLRepository) ListHomepageSections(ctx context.Context) ([]HomepageSection, error) {
	var values []HomepageSection
	err := r.db.WithContext(ctx).Order("sort_order asc, created_at asc").Find(&values).Error
	return values, err
}
func (r *SQLRepository) UpdateHomepageSection(ctx context.Context, value *HomepageSection) error {
	return r.db.WithContext(ctx).Save(value).Error
}
func (r *SQLRepository) ReorderHomepageSections(ctx context.Context, ids []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for index, id := range ids {
			result := tx.Model(&HomepageSection{}).Where("id = ?", id).Update("sort_order", index*10)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return ErrHomepageSectionNotFound
			}
		}
		return nil
	})
}

func (s *service) CreateStorefrontCollection(ctx context.Context, req StorefrontCollectionRequest) (*StorefrontCollectionResponse, error) {
	if err := validateCollectionRequest(req); err != nil || req.Status != StorefrontCollectionStatusDraft {
		return nil, ErrInvalidStorefrontCollection
	}
	value := &StorefrontCollection{Name: strings.TrimSpace(req.Name), Slug: sanitizeSlug(req.Slug), Description: strings.TrimSpace(req.Description), Status: req.Status, StartsAt: req.StartsAt, EndsAt: req.EndsAt}
	section := &HomepageSection{Kind: HomepageSectionKindCollection, CollectionID: &value.ID, Title: value.Name, Description: value.Description, ActionLabel: "View collection", Enabled: true, SortOrder: 1000}
	if id, err := uuid.NewV7(); err == nil {
		value.ID = id.String()
		section.CollectionID = &value.ID
	}
	if err := s.repo.CreateStorefrontCollection(ctx, value, section); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicateSlug
		}
		return nil, err
	}
	return s.GetStorefrontCollection(ctx, value.ID)
}
func (s *service) GetStorefrontCollection(ctx context.Context, id string) (*StorefrontCollectionResponse, error) {
	value, err := s.repo.FindStorefrontCollectionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	response := toStorefrontCollectionResponse(value)
	return &response, nil
}
func (s *service) ListStorefrontCollections(ctx context.Context) ([]StorefrontCollectionResponse, error) {
	values, err := s.repo.ListStorefrontCollections(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]StorefrontCollectionResponse, len(values))
	for i := range values {
		out[i] = toStorefrontCollectionResponse(&values[i])
	}
	return out, nil
}
func (s *service) UpdateStorefrontCollection(ctx context.Context, id string, req StorefrontCollectionRequest) (*StorefrontCollectionResponse, error) {
	if err := validateCollectionRequest(req); err != nil {
		return nil, err
	}
	value, err := s.repo.FindStorefrontCollectionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if value.Status == StorefrontCollectionStatusArchived {
		return nil, ErrInvalidStorefrontCollection
	}
	nextSlug := sanitizeSlug(req.Slug)
	if value.PublishedAt != nil && nextSlug != value.Slug {
		return nil, ErrCollectionSlugImmutable
	}
	if req.Status == StorefrontCollectionStatusActive && len(value.Products) == 0 {
		return nil, ErrInvalidStorefrontCollection
	}
	value.Name, value.Slug, value.Description, value.Status, value.StartsAt, value.EndsAt = strings.TrimSpace(req.Name), nextSlug, strings.TrimSpace(req.Description), req.Status, req.StartsAt, req.EndsAt
	if req.Status == StorefrontCollectionStatusActive && value.PublishedAt == nil {
		now := time.Now()
		value.PublishedAt = &now
	}
	if err := s.repo.UpdateStorefrontCollection(ctx, value); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicateSlug
		}
		return nil, err
	}
	return s.GetStorefrontCollection(ctx, id)
}
func (s *service) ArchiveStorefrontCollection(ctx context.Context, id string) error {
	value, err := s.repo.FindStorefrontCollectionByID(ctx, id)
	if err != nil {
		return err
	}
	if value.Status == StorefrontCollectionStatusArchived {
		return ErrInvalidStorefrontCollection
	}
	return s.repo.ArchiveStorefrontCollection(ctx, id)
}
func (s *service) ReplaceStorefrontCollectionProducts(ctx context.Context, id string, req ReplaceStorefrontCollectionProductsRequest) (*StorefrontCollectionResponse, error) {
	value, err := s.repo.FindStorefrontCollectionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if value.Status == StorefrontCollectionStatusArchived {
		return nil, ErrInvalidStorefrontCollection
	}
	seen := map[string]bool{}
	products := make([]StorefrontCollectionProduct, len(req.Products))
	for i, input := range req.Products {
		if input.ProductID == "" || input.SortOrder < 0 || seen[input.ProductID] {
			return nil, ErrInvalidStorefrontCollection
		}
		seen[input.ProductID] = true
		product, err := s.repo.FindProductByID(ctx, input.ProductID)
		if err != nil {
			return nil, err
		}
		if product.Status == ProductStatusArchived || product.SellingMode != PublicProductSellingModeReadyStock {
			return nil, ErrCollectionProductIneligible
		}
		products[i] = StorefrontCollectionProduct{CollectionID: id, ProductID: input.ProductID, SortOrder: input.SortOrder}
	}
	if value.Status == StorefrontCollectionStatusActive && len(products) == 0 {
		return nil, ErrInvalidStorefrontCollection
	}
	if err := s.repo.ReplaceStorefrontCollectionProducts(ctx, id, products); err != nil {
		return nil, err
	}
	return s.GetStorefrontCollection(ctx, id)
}

func (s *service) GetPublicStorefrontCollection(ctx context.Context, slug string) (*PublicStorefrontCollectionResponse, error) {
	value, err := s.repo.FindPublicStorefrontCollectionBySlug(ctx, sanitizeSlug(slug), time.Now())
	if err != nil {
		return nil, err
	}
	out, err := s.resolvePublicStorefrontCollection(ctx, value)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
func (s *service) ListHomepageSections(ctx context.Context) ([]HomepageSectionResponse, error) {
	return s.repo.ListHomepageSections(ctx)
}
func (s *service) UpdateHomepageSection(ctx context.Context, id string, req UpdateHomepageSectionRequest) (*HomepageSectionResponse, error) {
	if strings.TrimSpace(req.Title) == "" || (req.Enabled && strings.TrimSpace(req.ActionLabel) == "") {
		return nil, ErrInvalidHomepageSection
	}
	values, err := s.repo.ListHomepageSections(ctx)
	if err != nil {
		return nil, err
	}
	for i := range values {
		if values[i].ID == id {
			values[i].Title, values[i].Description, values[i].ActionLabel, values[i].Enabled = strings.TrimSpace(req.Title), strings.TrimSpace(req.Description), strings.TrimSpace(req.ActionLabel), req.Enabled
			if err := s.repo.UpdateHomepageSection(ctx, &values[i]); err != nil {
				return nil, err
			}
			return &values[i], nil
		}
	}
	return nil, ErrHomepageSectionNotFound
}
func (s *service) ReorderHomepageSections(ctx context.Context, req ReorderHomepageSectionsRequest) ([]HomepageSectionResponse, error) {
	current, err := s.repo.ListHomepageSections(ctx)
	if err != nil {
		return nil, err
	}
	if len(current) != len(req.SectionIDs) {
		return nil, ErrInvalidHomepageSection
	}
	expected := map[string]bool{}
	for _, item := range current {
		expected[item.ID] = true
	}
	seen := map[string]bool{}
	for _, id := range req.SectionIDs {
		if !expected[id] || seen[id] {
			return nil, ErrInvalidHomepageSection
		}
		seen[id] = true
	}
	if err := s.repo.ReorderHomepageSections(ctx, req.SectionIDs); err != nil {
		return nil, err
	}
	return s.repo.ListHomepageSections(ctx)
}
func (s *service) GetPublicHomepage(ctx context.Context) (*PublicHomepageResponse, error) {
	now := time.Now()
	heroSlides, err := s.ListPublicHeroSlides(ctx)
	if err != nil {
		return nil, err
	}
	categories, err := s.ListPublicCategories(ctx)
	if err != nil {
		return nil, err
	}
	latest, err := s.ListPublicProducts(ctx, PublicProductFilter{Page: 1, Limit: 6, Sort: PublicProductSortNewest, SellingMode: PublicProductSellingModeReadyStock})
	if err != nil {
		return nil, err
	}
	featured := true
	trending, err := s.ListPublicProducts(ctx, PublicProductFilter{Featured: &featured, Page: 1, Limit: 3, Sort: PublicProductSortNewest, SellingMode: PublicProductSellingModeReadyStock})
	if err != nil {
		return nil, err
	}
	saleCandidates, err := s.ListPublicProducts(ctx, PublicProductFilter{Page: 1, Limit: 24, Sort: PublicProductSortNewest, SellingMode: PublicProductSellingModeReadyStock})
	if err != nil {
		return nil, err
	}
	sections, err := s.repo.ListHomepageSections(ctx)
	if err != nil {
		return nil, err
	}
	out := PublicHomepageResponse{HeroSlides: heroSlides, Categories: categories, Sections: []PublicHomepageSectionResponse{}}
	for _, section := range sections {
		if !section.Enabled {
			continue
		}
		item := PublicHomepageSectionResponse{ID: section.ID, Kind: section.Kind, Title: section.Title, Description: section.Description, ActionLabel: section.ActionLabel, SortOrder: section.SortOrder}
		switch section.Kind {
		case "new_arrivals":
			item.Products = takePublicProducts(latest.Data, 0, 3)
		case "fresh_formats":
			item.Products = takePublicProducts(latest.Data, 3, 6)
		case "trending_now":
			item.Products = takePublicProducts(trending.Data, 0, 3)
		case "on_sale":
			item.Products = takeSaleProducts(saleCandidates.Data, 3)
		}
		if section.CollectionID != nil {
			collection, err := s.repo.FindStorefrontCollectionByID(ctx, *section.CollectionID)
			if err != nil || collection.Status != StorefrontCollectionStatusActive || (collection.StartsAt != nil && collection.StartsAt.After(now)) || (collection.EndsAt != nil && !collection.EndsAt.After(now)) {
				continue
			}
			public, err := s.resolvePublicStorefrontCollection(ctx, collection)
			if err != nil {
				return nil, err
			}
			if len(public.Products) == 0 {
				continue
			}
			item.Collection = &public
		}
		out.Sections = append(out.Sections, item)
	}
	return &out, nil
}

func takePublicProducts(products []PublicProductResponse, start, end int) []PublicProductResponse {
	if start >= len(products) {
		return []PublicProductResponse{}
	}
	if end > len(products) {
		end = len(products)
	}
	return append([]PublicProductResponse(nil), products[start:end]...)
}

func takeSaleProducts(products []PublicProductResponse, limit int) []PublicProductResponse {
	out := make([]PublicProductResponse, 0, limit)
	for _, product := range products {
		onSale := false
		for _, variant := range product.Variants {
			if variant.Offer.OnSale {
				onSale = true
				break
			}
		}
		if onSale {
			out = append(out, product)
			if len(out) == limit {
				break
			}
		}
	}
	return out
}

func toStorefrontCollectionResponse(value *StorefrontCollection) StorefrontCollectionResponse {
	out := StorefrontCollectionResponse{ID: value.ID, Name: value.Name, Slug: value.Slug, Description: value.Description, Status: value.Status, StartsAt: value.StartsAt, EndsAt: value.EndsAt, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt, Products: []StorefrontCollectionProductResponse{}}
	if value.Section != nil {
		out.SectionID = value.Section.ID
	}
	for _, membership := range value.Products {
		out.Products = append(out.Products, StorefrontCollectionProductResponse{ProductID: membership.ProductID, SortOrder: membership.SortOrder, Product: ToProductResponse(&membership.Product)})
	}
	return out
}
func (s *service) resolvePublicStorefrontCollection(ctx context.Context, value *StorefrontCollection) (PublicStorefrontCollectionResponse, error) {
	ids := make([]string, len(value.Products))
	for index, membership := range value.Products {
		ids[index] = membership.ProductID
	}
	products, err := s.repo.ListPublicProductsByIDs(ctx, ids)
	if err != nil {
		return PublicStorefrontCollectionResponse{}, err
	}
	byID := make(map[string]Product, len(products))
	for _, product := range products {
		byID[product.ID] = product
	}
	out := PublicStorefrontCollectionResponse{ID: value.ID, Name: value.Name, Slug: value.Slug, Description: value.Description, Products: []PublicProductResponse{}}
	for _, id := range ids {
		if product, ok := byID[id]; ok {
			out.Products = append(out.Products, ToPublicProductResponse(&product))
		}
	}
	return out, nil
}

func (r *SQLRepository) ListPublicProductsByIDs(ctx context.Context, ids []string) ([]Product, error) {
	if len(ids) == 0 {
		return []Product{}, nil
	}
	var products []Product
	visibleCategories := `WITH RECURSIVE visible AS (SELECT id,parent_category_id FROM categories WHERE parent_category_id IS NULL AND status='active' AND deleted_at IS NULL UNION ALL SELECT child.id,child.parent_category_id FROM categories child JOIN visible parent ON parent.id=child.parent_category_id WHERE child.status='active' AND child.deleted_at IS NULL) SELECT id FROM visible`
	err := preloadProductRelations(r.db.WithContext(ctx)).Where("products.id IN ? AND products.status = ? AND products.selling_mode = ? AND products.category_id IN ("+visibleCategories+") AND EXISTS (SELECT 1 FROM product_images pi WHERE pi.product_id=products.id AND pi.is_primary=true AND pi.deleted_at IS NULL) AND EXISTS (SELECT 1 FROM product_variants pv WHERE pv.product_id=products.id AND pv.active=true)", ids, ProductStatusActive, PublicProductSellingModeReadyStock).Find(&products).Error
	if err == nil {
		err = hydrateInventoryBalances(r.db.WithContext(ctx), products)
	}
	if err == nil {
		err = hydratePublicProductCategories(r.db.WithContext(ctx), products)
	}
	return products, err
}
