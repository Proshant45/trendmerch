package seo

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IndexItem struct {
	Slug         string    `json:"slug"`
	LastModified time.Time `json:"last_modified"`
	ImageURL     string    `json:"image_url,omitempty"`
}

type IndexResponse struct {
	GeneratedAt time.Time   `json:"generated_at"`
	Products    []IndexItem `json:"products"`
	Categories  []IndexItem `json:"categories"`
	Collections []IndexItem `json:"collections"`
	Drops       []IndexItem `json:"drops"`
}

type Repository interface {
	PublicIndex(context.Context, time.Time) (*IndexResponse, error)
}

type SQLRepository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *SQLRepository { return &SQLRepository{db: db} }

func (r *SQLRepository) PublicIndex(ctx context.Context, now time.Time) (*IndexResponse, error) {
	response := &IndexResponse{GeneratedAt: now, Products: []IndexItem{}, Categories: []IndexItem{}, Collections: []IndexItem{}, Drops: []IndexItem{}}

	productQuery := `
		WITH RECURSIVE public_categories AS (
			SELECT c.id, c.updated_at AS path_updated_at
			FROM categories c
			WHERE c.parent_category_id IS NULL AND c.status = 'active' AND c.deleted_at IS NULL
			UNION ALL
			SELECT child.id, GREATEST(parent.path_updated_at, child.updated_at) AS path_updated_at
			FROM categories child
			JOIN public_categories parent ON parent.id = child.parent_category_id
			WHERE child.status = 'active' AND child.deleted_at IS NULL
		)
		SELECT p.slug,
		       GREATEST(
		           p.updated_at,
		           c.path_updated_at,
		           COALESCE((SELECT MAX(pi.updated_at) FROM product_images pi WHERE pi.product_id = p.id AND pi.deleted_at IS NULL), p.updated_at),
		           COALESCE((SELECT MAX(pv.updated_at) FROM product_variants pv WHERE pv.product_id = p.id AND pv.active = true), p.updated_at),
		           COALESCE((SELECT MAX(pcs.updated_at) FROM product_content_sections pcs WHERE pcs.product_id = p.id), p.updated_at),
		           COALESCE((SELECT MAX(ps.updated_at) FROM product_specifications ps WHERE ps.product_id = p.id), p.updated_at),
		           COALESCE((SELECT MAX(psale.updated_at) FROM product_sales psale WHERE psale.product_id = p.id), p.updated_at),
		           COALESCE((SELECT MAX(po.updated_at) FROM product_options po WHERE po.product_id = p.id), p.updated_at),
		           COALESCE((SELECT MAX(pov.updated_at) FROM product_option_values pov JOIN product_options po ON po.id = pov.product_option_id WHERE po.product_id = p.id), p.updated_at)
		       ) AS last_modified,
		       COALESCE((
		           SELECT pi.url
		           FROM product_images pi
		           WHERE pi.product_id = p.id AND pi.is_primary = true AND pi.deleted_at IS NULL
		           ORDER BY pi.sort_order ASC
		           LIMIT 1
		       ), '') AS image_url
		FROM products p
		JOIN public_categories c ON c.id = p.category_id
		WHERE p.status = 'active'
		  AND EXISTS (SELECT 1 FROM product_images pi WHERE pi.product_id = p.id AND pi.is_primary = true AND pi.deleted_at IS NULL)
		  AND EXISTS (SELECT 1 FROM product_variants pv WHERE pv.product_id = p.id AND pv.active = true)
		ORDER BY p.slug`
	if err := r.db.WithContext(ctx).Raw(productQuery).Scan(&response.Products).Error; err != nil {
		return nil, err
	}

	categoryQuery := `
		WITH RECURSIVE public_categories AS (
			SELECT c.id, c.parent_category_id, c.slug, c.updated_at
			FROM categories c
			WHERE c.parent_category_id IS NULL AND c.status = 'active' AND c.deleted_at IS NULL
			UNION ALL
			SELECT child.id, child.parent_category_id, child.slug, child.updated_at
			FROM categories child
			JOIN public_categories parent ON parent.id = child.parent_category_id
			WHERE child.status = 'active' AND child.deleted_at IS NULL
		)
		SELECT slug, updated_at AS last_modified, '' AS image_url FROM public_categories ORDER BY slug`
	if err := r.db.WithContext(ctx).Raw(categoryQuery).Scan(&response.Categories).Error; err != nil {
		return nil, err
	}

	collectionQuery := `
		SELECT sc.slug, GREATEST(sc.updated_at, COALESCE(MAX(scp.created_at), sc.updated_at)) AS last_modified, '' AS image_url
		FROM storefront_collections sc
		LEFT JOIN storefront_collection_products scp ON scp.collection_id = sc.id
		WHERE sc.status = 'active' AND (sc.starts_at IS NULL OR sc.starts_at <= ?) AND (sc.ends_at IS NULL OR sc.ends_at > ?)
		GROUP BY sc.id, sc.slug, sc.updated_at
		ORDER BY sc.slug`
	if err := r.db.WithContext(ctx).Raw(collectionQuery, now, now).Scan(&response.Collections).Error; err != nil {
		return nil, err
	}

	dropQuery := `
		SELECT d.slug, GREATEST(d.updated_at, COALESCE(MAX(dtv.created_at), d.updated_at)) AS last_modified, '' AS image_url
		FROM drops d
		LEFT JOIN drop_term_versions dtv ON dtv.drop_id = d.id
		WHERE d.status IN ('live', 'closed', 'production_pending', 'in_production', 'production_complete', 'archived')
		GROUP BY d.id, d.slug, d.updated_at
		ORDER BY d.slug`
	if err := r.db.WithContext(ctx).Raw(dropQuery).Scan(&response.Drops).Error; err != nil {
		return nil, err
	}

	return response, nil
}

type Service struct {
	repository Repository
	now        func() time.Time
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) Index(ctx context.Context) (*IndexResponse, error) {
	return s.repository.PublicIndex(ctx, s.now())
}

type Handler struct{ service *Service }

func NewHandler(db *gorm.DB) *Handler { return &Handler{service: NewService(NewRepository(db))} }

func (h *Handler) Index(c *gin.Context) {
	response, err := h.service.Index(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not build public SEO index"})
		return
	}
	c.JSON(http.StatusOK, response)
}
