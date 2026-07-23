package siteops

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type SearchProductSuggestion struct {
	Type          string `json:"type"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	ImageURL      string `json:"image_url,omitempty"`
	CategoryName  string `json:"category_name,omitempty"`
	StartingPrice int    `json:"starting_price"`
}

type SearchTaxonomySuggestion struct {
	Type        string `json:"type"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description,omitempty"`
}

type SearchSuggestionResponse struct {
	Query        string                     `json:"query"`
	TotalResults int64                      `json:"total_results"`
	Products     []SearchProductSuggestion  `json:"products"`
	Categories   []SearchTaxonomySuggestion `json:"categories"`
	Collections  []SearchTaxonomySuggestion `json:"collections"`
}

type SearchEventInput struct {
	EventType    string `json:"event_type"`
	Query        string `json:"query"`
	Source       string `json:"source"`
	ResultCount  int    `json:"result_count"`
	CategorySlug string `json:"category_slug,omitempty"`
	Sort         string `json:"sort,omitempty"`
	SelectedType string `json:"selected_type,omitempty"`
	SelectedSlug string `json:"selected_slug,omitempty"`
}

func normalizeSearchQuery(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(value), " "))
}

func (h *Handler) SearchSuggestions(c *gin.Context) {
	if h.limited(c, "search-suggestions", 240) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
		return
	}
	query := normalizeSearchQuery(c.Query("q"))
	if utf8.RuneCountInString(query) < 2 || utf8.RuneCountInString(query) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query must be between 2 and 100 characters"})
		return
	}
	limit := 8
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = min(parsed, 10)
		}
	}
	pattern := "%" + query + "%"
	args := map[string]any{"query": query, "pattern": pattern, "prefix": query + "%", "limit": min(4, limit)}
	visible := `WITH RECURSIVE visible AS (SELECT id,parent_category_id FROM categories WHERE parent_category_id IS NULL AND status='active' AND deleted_at IS NULL UNION ALL SELECT c.id,c.parent_category_id FROM categories c JOIN visible v ON v.id=c.parent_category_id WHERE c.status='active' AND c.deleted_at IS NULL)`
	match := `(lower(p.name) LIKE @pattern OR lower(COALESCE(p.product_code,'')) LIKE @pattern OR lower(COALESCE(p.description,'')) LIKE @pattern OR similarity(lower(p.name),@query)>=0.2 OR EXISTS (SELECT 1 FROM categories sc WHERE sc.id=p.category_id AND (lower(sc.name) LIKE @pattern OR similarity(lower(sc.name),@query)>=0.2)) OR EXISTS (SELECT 1 FROM storefront_collection_products scp JOIN storefront_collections scol ON scol.id=scp.collection_id WHERE scp.product_id=p.id AND scol.status='active' AND (lower(scol.name) LIKE @pattern OR similarity(lower(scol.name),@query)>=0.2)))`
	products := make([]SearchProductSuggestion, 0)
	productSQL := visible + ` SELECT 'product' type,p.name,p.slug,COALESCE(pi.url,'') image_url,c.name category_name,COALESCE(MIN(pv.price_override),p.base_price) starting_price FROM products p JOIN visible v ON v.id=p.category_id JOIN categories c ON c.id=p.category_id JOIN product_variants pv ON pv.product_id=p.id AND pv.active=true JOIN product_images pi ON pi.product_id=p.id AND pi.is_primary=true AND pi.deleted_at IS NULL WHERE p.status='active' AND p.selling_mode='ready_stock' AND ` + match + ` GROUP BY p.id,pi.url,c.name ORDER BY CASE WHEN lower(p.name)=@query THEN 0 WHEN lower(p.name) LIKE @prefix THEN 1 WHEN lower(COALESCE(p.product_code,''))=@query THEN 2 ELSE 3 END,similarity(lower(p.name),@query) DESC,p.created_at DESC LIMIT @limit`
	if err := h.service.db.WithContext(c).Raw(productSQL, args).Scan(&products).Error; err != nil {
		fail(c, err)
		return
	}
	var total int64
	countSQL := visible + ` SELECT count(DISTINCT p.id) FROM products p JOIN visible v ON v.id=p.category_id WHERE p.status='active' AND p.selling_mode='ready_stock' AND EXISTS (SELECT 1 FROM product_variants pv WHERE pv.product_id=p.id AND pv.active=true) AND EXISTS (SELECT 1 FROM product_images pi WHERE pi.product_id=p.id AND pi.is_primary=true AND pi.deleted_at IS NULL) AND ` + match
	if err := h.service.db.WithContext(c).Raw(countSQL, args).Scan(&total).Error; err != nil {
		fail(c, err)
		return
	}
	categories := make([]SearchTaxonomySuggestion, 0)
	categoryLimit := min(2, max(0, limit-len(products)))
	if categoryLimit > 0 {
		h.service.db.WithContext(c).Raw(`SELECT 'category' type,name,slug,description FROM categories WHERE status='active' AND deleted_at IS NULL AND (lower(name) LIKE ? OR similarity(lower(name),?)>=0.2) ORDER BY CASE WHEN lower(name)=? THEN 0 WHEN lower(name) LIKE ? THEN 1 ELSE 2 END,similarity(lower(name),?) DESC LIMIT ?`, pattern, query, query, query+"%", query, categoryLimit).Scan(&categories)
	}
	collections := make([]SearchTaxonomySuggestion, 0)
	collectionLimit := min(2, max(0, limit-len(products)-len(categories)))
	if collectionLimit > 0 {
		h.service.db.WithContext(c).Raw(`SELECT 'collection' type,name,slug,description FROM storefront_collections WHERE status='active' AND (starts_at IS NULL OR starts_at<=CURRENT_TIMESTAMP) AND (ends_at IS NULL OR ends_at>CURRENT_TIMESTAMP) AND (lower(name) LIKE ? OR lower(description) LIKE ? OR similarity(lower(name),?)>=0.2) ORDER BY CASE WHEN lower(name)=? THEN 0 WHEN lower(name) LIKE ? THEN 1 ELSE 2 END,similarity(lower(name),?) DESC LIMIT ?`, pattern, pattern, query, query, query+"%", query, collectionLimit).Scan(&collections)
	}
	c.Header("Cache-Control", "public, max-age=30, stale-while-revalidate=60")
	c.JSON(http.StatusOK, SearchSuggestionResponse{Query: query, TotalResults: total, Products: products, Categories: categories, Collections: collections})
}

func (h *Handler) PopularSearches(c *gin.Context) {
	var queries []string
	h.service.db.WithContext(c).Raw(`SELECT normalized_query FROM storefront_search_query_daily WHERE day>=CURRENT_DATE-30 GROUP BY normalized_query ORDER BY SUM(submitted_count) DESC,normalized_query LIMIT 6`).Scan(&queries)
	if len(queries) == 0 {
		queries = []string{"T-shirts", "Hoodies", "Caps", "Bags", "Anime", "Bangla type"}
	}
	c.Header("Cache-Control", "public, max-age=300, stale-while-revalidate=600")
	c.JSON(http.StatusOK, gin.H{"queries": queries})
}

func (h *Handler) RecordSearchEvent(c *gin.Context) {
	if h.limited(c, "search-events", 120) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
		return
	}
	var in SearchEventInput
	if !bind(c, &in) {
		return
	}
	raw, normalized := strings.TrimSpace(in.Query), normalizeSearchQuery(in.Query)
	validEvent := in.EventType == "submitted" || in.EventType == "suggestion_selected" || in.EventType == "result_selected"
	validSource := in.Source == "navbar" || in.Source == "shop"
	if !validEvent || !validSource || utf8.RuneCountInString(normalized) < 2 || utf8.RuneCountInString(normalized) > 100 || in.ResultCount < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid search event"})
		return
	}
	now := time.Now().UTC()
	tx := h.service.db.WithContext(c).Begin()
	if err := tx.Exec(`INSERT INTO storefront_search_events(id,event_type,raw_query,normalized_query,source,result_count,category_slug,sort,selected_type,selected_slug,occurred_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)`, newID(), in.EventType, raw, normalized, in.Source, in.ResultCount, optionalString(in.CategorySlug), optionalString(in.Sort), optionalString(in.SelectedType), optionalString(in.SelectedSlug), now).Error; err != nil {
		tx.Rollback()
		fail(c, err)
		return
	}
	submitted, selected := 0, 0
	if in.EventType == "submitted" {
		submitted = 1
	} else {
		selected = 1
	}
	zero := 0
	if in.EventType == "submitted" && in.ResultCount == 0 {
		zero = 1
	}
	if err := tx.Exec(`INSERT INTO storefront_search_query_daily(day,normalized_query,source,submitted_count,selection_count,zero_result_count) VALUES (?,?,?,?,?,?) ON CONFLICT(day,normalized_query,source) DO UPDATE SET submitted_count=storefront_search_query_daily.submitted_count+EXCLUDED.submitted_count,selection_count=storefront_search_query_daily.selection_count+EXCLUDED.selection_count,zero_result_count=storefront_search_query_daily.zero_result_count+EXCLUDED.zero_result_count`, now.Format("2006-01-02"), normalized, in.Source, submitted, selected, zero).Error; err != nil {
		tx.Rollback()
		fail(c, err)
		return
	}
	if err := tx.Exec(`DELETE FROM storefront_search_events WHERE occurred_at<CURRENT_TIMESTAMP-INTERVAL '90 days'`).Error; err != nil {
		tx.Rollback()
		fail(c, err)
		return
	}
	if err := tx.Commit().Error; err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func optionalString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return strings.TrimSpace(value)
}
