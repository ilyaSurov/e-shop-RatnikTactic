// internal/repository/category_repository.go
package repository

import (
	"backend/internal/model"
	"context"

	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) CreateCategory(ctx context.Context, c *model.Category) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *CategoryRepository) GetCategories(ctx context.Context) ([]model.Category, error) {
	var c []model.Category
	// Все категории (корневые и подкатегории) — для витрины, дерева в шапке и админки.
	q := r.db.WithContext(ctx).Order("(main_category_id IS NULL) DESC, main_category_id NULLS LAST, title ASC")
	if err := q.Find(&c).Error; err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CategoryRepository) GetCategoryBySlug(ctx context.Context, slug string) (*model.Category, error) {
	var c model.Category
	if err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// ListSubtreeCategoryIDs returns rootID and all descendant category ids (BFS over main_category_id).
func (r *CategoryRepository) ListSubtreeCategoryIDs(ctx context.Context, rootID uint) ([]uint, error) {
	var all []model.Category
	if err := r.db.WithContext(ctx).Find(&all).Error; err != nil {
		return nil, err
	}
	byParent := make(map[uint][]uint)
	known := make(map[uint]bool)
	for _, c := range all {
		known[c.ID] = true
		if c.MainCategoryID != nil {
			p := *c.MainCategoryID
			byParent[p] = append(byParent[p], c.ID)
		}
	}
	if !known[rootID] {
		return nil, gorm.ErrRecordNotFound
	}
	out := []uint{rootID}
	queue := []uint{rootID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, ch := range byParent[cur] {
			out = append(out, ch)
			queue = append(queue, ch)
		}
	}
	return out, nil
}

// CategorySlugExists returns true if another row (excluding excludeID) has this slug. excludeID 0 = no exclusion.
func (r *CategoryRepository) CategorySlugExists(ctx context.Context, slug string, excludeID uint) (bool, error) {
	q := r.db.WithContext(ctx).Model(&model.Category{}).Where("slug = ?", slug)
	if excludeID != 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *CategoryRepository) GetCategoryByID(ctx context.Context, categoryID uint) (*model.Category, error) {
	var category model.Category
	if err := r.db.WithContext(ctx).First(&category, categoryID).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *CategoryRepository) UpdateCategory(ctx context.Context, category *model.Category) error {
	return r.db.WithContext(ctx).Save(category).Error
}

func (r *CategoryRepository) DeleteCategory(ctx context.Context, categoryID uint) error {
	return r.db.WithContext(ctx).Where("id = ?", categoryID).Delete(&model.Category{}).Error
}
