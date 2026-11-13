package catalog

import (
	"strings"
	"time"
)

const MaxGeneratedVariants = 100

const (
	OptionPresentationText  = "text"
	OptionPresentationColor = "color"
	OptionPresentationImage = "image"
)

type ProductOption struct {
	ID               string               `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID        string               `gorm:"type:uuid;not null" json:"product_id"`
	Name             string               `gorm:"type:text;not null" json:"name"`
	PresentationType string               `gorm:"type:text;not null;default:text" json:"presentation_type"`
	SortOrder        int                  `gorm:"not null;default:0" json:"sort_order"`
	Active           bool                 `gorm:"not null;default:true" json:"active"`
	Values           []ProductOptionValue `gorm:"foreignKey:ProductOptionID" json:"values"`
	CreatedAt        time.Time            `json:"created_at"`
	UpdatedAt        time.Time            `json:"updated_at"`
}

func (ProductOption) TableName() string { return "product_options" }

type ProductOptionValue struct {
	ID              string    `gorm:"type:uuid;primaryKey" json:"id"`
	ProductOptionID string    `gorm:"type:uuid;not null" json:"product_option_id"`
	Label           string    `gorm:"type:text;not null" json:"label"`
	SwatchHex       string    `gorm:"type:text" json:"swatch_hex,omitempty"`
	ImageURL        string    `gorm:"type:text" json:"image_url,omitempty"`
	SortOrder       int       `gorm:"not null;default:0" json:"sort_order"`
	Active          bool      `gorm:"not null;default:true" json:"active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (ProductOptionValue) TableName() string { return "product_option_values" }

type VariantOptionValue struct {
	VariantID     string `gorm:"type:uuid;primaryKey"`
	OptionValueID string `gorm:"type:uuid;primaryKey"`
}

func (VariantOptionValue) TableName() string { return "variant_option_values" }

type VariantCombination struct {
	Key       string   `json:"key"`
	ValueIDs  []string `json:"option_value_ids"`
	ValueText []string `json:"option_values"`
}

type ConfigureProductOptionsRequest struct {
	Options []ProductOptionInput `json:"options"`
}

type ProductOptionInput struct {
	ID               string                    `json:"id"`
	Name             string                    `json:"name" binding:"required"`
	PresentationType string                    `json:"presentation_type"`
	SortOrder        int                       `json:"sort_order"`
	Values           []ProductOptionValueInput `json:"values" binding:"required"`
}

type ProductOptionValueInput struct {
	ID        string `json:"id"`
	Label     string `json:"label" binding:"required"`
	SwatchHex string `json:"swatch_hex"`
	ImageURL  string `json:"image_url"`
	SortOrder int    `json:"sort_order"`
}

type ProductOptionsResponse struct {
	Options  []ProductOption   `json:"options"`
	Variants []VariantResponse `json:"variants"`
}

func BuildVariantCombinations(options []ProductOption, limit int) ([]VariantCombination, error) {
	if limit <= 0 {
		limit = MaxGeneratedVariants
	}
	if len(options) == 0 {
		return []VariantCombination{{Key: "default"}}, nil
	}

	combinations := []VariantCombination{{}}
	for i := range options {
		activeValues := options[i].Values
		if len(activeValues) == 0 {
			return nil, ErrOptionHasNoValues
		}
		if len(combinations) > limit/len(activeValues) {
			return nil, ErrVariantLimitExceeded
		}
		next := make([]VariantCombination, 0, len(combinations)*len(activeValues))
		for _, combination := range combinations {
			for _, value := range activeValues {
				valueIDs := append(append([]string{}, combination.ValueIDs...), value.ID)
				valueText := append(append([]string{}, combination.ValueText...), value.Label)
				next = append(next, VariantCombination{
					Key:       strings.Join(valueIDs, ":"),
					ValueIDs:  valueIDs,
					ValueText: valueText,
				})
			}
		}
		combinations = next
	}
	return combinations, nil
}
