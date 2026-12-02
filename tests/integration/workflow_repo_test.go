//go:build integration

package integration

import (
	"encoding/json"
	"strconv"
	"testing"

	"workflow-engine/models"
	"workflow-engine/repos"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Replays an execute that read the workflow before a new DSL was saved.
// With the old whole-row db.Save, its status write put the stale DSL back.
func TestUpdateStatus_DoesNotOverwriteNewerDSL(t *testing.T) {
	truncateTables(t)
	repo := repos.NewWorkflowRepository(testDB)

	dslA := json.RawMessage(`{"steps":[{"type":"action","action":"approve"}]}`)
	dslB := json.RawMessage(`{"steps":[{"type":"action","action":"reject"}]}`)

	workflow := &models.Workflow{Name: "Race", Description: "lost update", DSL: dslA}
	require.NoError(t, repo.Create(workflow))
	id := strconv.Itoa(int(workflow.ID))

	stale, err := repo.GetByID(id)
	require.NoError(t, err)

	require.NoError(t, repo.UpdateDSL(workflow.ID, dslB))
	require.NoError(t, repo.UpdateStatus(stale.ID, "approved"))

	final, err := repo.GetByID(id)
	require.NoError(t, err)
	assert.JSONEq(t, string(dslB), string(final.DSL), "newer DSL must survive the status write")
	assert.Equal(t, "approved", final.Status)
}

func TestColumnUpdates_MissingWorkflow(t *testing.T) {
	truncateTables(t)
	repo := repos.NewWorkflowRepository(testDB)

	assert.ErrorIs(t, repo.UpdateStatus(99999, "approved"), models.ErrWorkflowNotFound)
	assert.ErrorIs(t, repo.UpdateDSL(99999, json.RawMessage(`{"steps":[]}`)), models.ErrWorkflowNotFound)
	assert.ErrorIs(t, repo.UpdateDetails(99999, "n", "d"), models.ErrWorkflowNotFound)
}
