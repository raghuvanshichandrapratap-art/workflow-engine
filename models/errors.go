package models

import "errors"

// ErrWorkflowNotFound is returned by the repo in place of the ORM's own
// not-found error, so handlers can map it to 404 without importing GORM.
var ErrWorkflowNotFound = errors.New("workflow not found")
