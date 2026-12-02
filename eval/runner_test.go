package eval

import (
	"testing"
	"time"

	"workflow-engine/models"
	"workflow-engine/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeAI always returns the same DSL, so RunCase can be graded without Groq.
type fakeAI struct{ dsl *models.DSL }

func (f fakeAI) GenerateDSL(string) (*models.DSL, string, time.Duration, error) {
	return f.dsl, "{}", 0, nil
}

func (f fakeAI) RetryDSL(string, string, []error) (*models.DSL, string, time.Duration, error) {
	return f.dsl, "{}", 0, nil
}

func grade(t *testing.T, dsl *models.DSL, tc TestCase) CaseResult {
	t.Helper()
	engine := services.NewExecutionEngineWithClient(OfflineWebhookClient())
	result := RunCase(fakeAI{dsl: dsl}, engine, tc)
	require.True(t, result.BehaviorChecked, "validation errors: %v", result.ValidationErrors)
	return result
}

func ageGate() models.Step {
	return models.Step{Type: "condition", Field: "age", Operator: "gt", Value: 18.0, OnPass: "next", OnFail: "reject"}
}

func emailStep() models.Step {
	return models.Step{Type: "action", Action: "send_email", Params: map[string]string{"template": "welcome"}}
}

var welcomeCase = TestCase{
	ID:          "welcome",
	Description: "If age is above 18, send a welcome email and approve. Otherwise reject.",
	SampleInputs: []SampleInput{
		{Input: map[string]interface{}{"age": 25.0}, ExpectedStatus: "approved", ExpectedActions: []string{"send_email"}},
		{Input: map[string]interface{}{"age": 15.0}, ExpectedStatus: "rejected", ExpectedActions: []string{}},
	},
}

// approve and reject only decide the status, which is graded on its own, so
// how a DSL reaches the decision must not affect grading.
func TestRunCase_DecisionStyleDoesNotAffectGrading(t *testing.T) {
	explicitApprove := &models.DSL{Steps: []models.Step{ageGate(), emailStep(), {Type: "action", Action: "approve"}}}
	defaultApprove := &models.DSL{Steps: []models.Step{ageGate(), emailStep()}}

	assert.True(t, grade(t, explicitApprove, welcomeCase).SemanticallyCorrect, "explicit approve step")
	assert.True(t, grade(t, defaultApprove, welcomeCase).SemanticallyCorrect, "approved by reaching the end")

	rejectAll := TestCase{
		ID:           "reject-all",
		Description:  "Reject every request.",
		SampleInputs: []SampleInput{{Input: map[string]interface{}{"age": 25.0}, ExpectedStatus: "rejected", ExpectedActions: []string{}}},
	}
	rejectAction := &models.DSL{Steps: []models.Step{{Type: "action", Action: "reject"}}}
	assert.True(t, grade(t, rejectAction, rejectAll).SemanticallyCorrect, "explicit reject action")
}

func TestRunCase_MissingSideEffectIsIncorrect(t *testing.T) {
	noEmail := &models.DSL{Steps: []models.Step{ageGate(), {Type: "action", Action: "approve"}}}

	result := grade(t, noEmail, welcomeCase)
	assert.False(t, result.SemanticallyCorrect)
	assert.False(t, result.SampleResults[0].Match, "approved but never sent the email")
}

func TestRunCase_WrongStatusIsIncorrect(t *testing.T) {
	inverted := &models.DSL{Steps: []models.Step{
		{Type: "condition", Field: "age", Operator: "lt", Value: 18.0, OnPass: "next", OnFail: "reject"},
		emailStep(),
	}}

	result := grade(t, inverted, welcomeCase)
	assert.False(t, result.SemanticallyCorrect)
}
