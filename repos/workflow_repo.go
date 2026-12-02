package repos

import (
	"encoding/json"
	"errors"

	"workflow-engine/models"

	"gorm.io/gorm"
)

type WorkflowRepository struct {
	db *gorm.DB
}

func NewWorkflowRepository(db *gorm.DB) *WorkflowRepository {
	return &WorkflowRepository{db: db}
}

func (r *WorkflowRepository) Create(workflow *models.Workflow) error {
	return r.db.Create(workflow).Error
}

func (r *WorkflowRepository) GetByID(id string) (*models.Workflow, error) {
	var workflow models.Workflow
	if err := r.db.First(&workflow, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrWorkflowNotFound
		}
		return nil, err
	}
	return &workflow, nil
}

// Update writes every column (db.Save). Production write paths use the
// column-specific methods below instead, so concurrent writers don't
// overwrite each other's columns with stale values.
func (r *WorkflowRepository) Update(workflow *models.Workflow) error {
	return r.db.Save(workflow).Error
}

func (r *WorkflowRepository) UpdateStatus(id uint, status string) error {
	return rowsOrNotFound(r.db.Model(&models.Workflow{ID: id}).Update("status", status))
}

func (r *WorkflowRepository) UpdateDSL(id uint, dsl json.RawMessage) error {
	return rowsOrNotFound(r.db.Model(&models.Workflow{ID: id}).Select("DSL").Updates(models.Workflow{DSL: dsl}))
}

func (r *WorkflowRepository) UpdateDetails(id uint, name, description string) error {
	return rowsOrNotFound(r.db.Model(&models.Workflow{ID: id}).Select("Name", "Description").
		Updates(models.Workflow{Name: name, Description: description}))
}

// rowsOrNotFound treats an update that matched no row as not found — the
// workflow was deleted between the caller's read and this write.
func rowsOrNotFound(tx *gorm.DB) error {
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return models.ErrWorkflowNotFound
	}
	return nil
}

func (r *WorkflowRepository) DeleteByID(id uint) error {
	return r.db.Delete(&models.Workflow{}, id).Error
}
