package arisstudy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"os"
	"strings"
	"time"
)

type TutorHarnessAction string

const (
	TutorHarnessAsk        TutorHarnessAction = "ask"
	TutorHarnessGeneralAsk TutorHarnessAction = "general_ask"
	TutorHarnessAnswer     TutorHarnessAction = "answer"
)

// TutorTrajectory is a fixed set of learner inputs replayed against every
// requested model. It does not append learner events or mutate course state.
type TutorTrajectory struct {
	Name      string                `json:"name"`
	CourseID  ID                    `json:"course_id"`
	LearnerID ID                    `json:"learner_id,omitempty"`
	Learner   *LearnerProfile       `json:"learner,omitempty"`
	Events    []Event               `json:"events,omitempty"`
	Steps     []TutorTrajectoryStep `json:"steps"`
}

type TutorTrajectoryStep struct {
	ID               string             `json:"id"`
	Action           TutorHarnessAction `json:"action"`
	NodeID           ID                 `json:"node_id,omitempty"`
	KnowledgePointID ID                 `json:"knowledge_point_id,omitempty"`
	ProblemID        ID                 `json:"problem_id,omitempty"`
	ScreenIndex      int                `json:"screen_index,omitempty"`
	Text             string             `json:"text"`
}

type TutorHarnessConfig struct {
	Bin        string
	Backend    LLMBackend
	Models     []string
	Effort     string
	CWD        string
	Course     Course
	Trajectory TutorTrajectory
	Logger     Logger
}

type TutorHarnessReport struct {
	Name        string                    `json:"name"`
	CourseID    ID                        `json:"course_id"`
	CourseTitle string                    `json:"course_title"`
	GeneratedAt time.Time                 `json:"generated_at"`
	Trajectory  TutorTrajectory           `json:"trajectory"`
	Models      []TutorHarnessModelResult `json:"models"`
}

type TutorHarnessModelResult struct {
	Model  string                   `json:"model"`
	Effort string                   `json:"effort"`
	Steps  []TutorHarnessStepResult `json:"steps"`
}

type TutorHarnessStepResult struct {
	StepID       string             `json:"step_id"`
	Action       TutorHarnessAction `json:"action"`
	Input        string             `json:"input"`
	Output       string             `json:"output,omitempty"`
	Satisfactory *bool              `json:"satisfactory,omitempty"`
	Feedback     string             `json:"feedback,omitempty"`
	Hint         string             `json:"hint,omitempty"`
	Prompt       string             `json:"prompt"`
	Raw          string             `json:"raw,omitempty"`
	ThreadID     string             `json:"thread_id,omitempty"`
	Error        string             `json:"error,omitempty"`
}

func LoadTutorTrajectory(path string) (TutorTrajectory, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return TutorTrajectory{}, err
	}
	var trajectory TutorTrajectory
	if err := json.Unmarshal(data, &trajectory); err != nil {
		return TutorTrajectory{}, err
	}
	return trajectory, nil
}

func (trajectory TutorTrajectory) Validate(course Course) error {
	if trajectory.CourseID == "" {
		return errors.New("trajectory course_id is required")
	}
	if trajectory.CourseID != course.ID {
		return fmt.Errorf("trajectory course %q does not match loaded course %q", trajectory.CourseID, course.ID)
	}
	if len(trajectory.Steps) == 0 {
		return errors.New("trajectory must contain at least one step")
	}
	graph, err := NewGraph(course)
	if err != nil {
		return err
	}
	learnerID := harnessLearner(trajectory).LearnerID
	for index, event := range trajectory.Events {
		if event.LearnerID != learnerID {
			return fmt.Errorf("event %d learner %q does not match trajectory learner %q", index+1, event.LearnerID, learnerID)
		}
		if event.CourseID != "" && event.CourseID != course.ID {
			return fmt.Errorf("event %d course %q is unavailable in the single-course harness", index+1, event.CourseID)
		}
	}
	seen := map[string]bool{}
	for index, step := range trajectory.Steps {
		location := fmt.Sprintf("step %d", index+1)
		if strings.TrimSpace(step.ID) == "" {
			return fmt.Errorf("%s id is required", location)
		}
		if seen[step.ID] {
			return fmt.Errorf("duplicate trajectory step id %q", step.ID)
		}
		seen[step.ID] = true
		if strings.TrimSpace(step.Text) == "" {
			return fmt.Errorf("%s text is required", location)
		}
		switch step.Action {
		case TutorHarnessGeneralAsk:
			continue
		case TutorHarnessAsk:
			node, ok := graph.Nodes[step.NodeID]
			if !ok {
				return fmt.Errorf("%s references missing node %q", location, step.NodeID)
			}
			problemScreen, err := isProblemScreen(node, step.ScreenIndex)
			if err != nil {
				return fmt.Errorf("%s: %w", location, err)
			}
			if problemScreen {
				return fmt.Errorf("%s asks the tutor on a problem screen, where tutor chat is disabled", location)
			}
		case TutorHarnessAnswer:
			_, _, problem, err := findProblem(course, step.NodeID, step.KnowledgePointID, step.ProblemID)
			if err != nil {
				return fmt.Errorf("%s: %w", location, err)
			}
			if problem.Type != ProblemWritten && problem.Type != "" {
				return fmt.Errorf("%s answer action must target a written problem for model comparison", location)
			}
		default:
			return fmt.Errorf("%s has unknown action %q", location, step.Action)
		}
	}
	return nil
}

func RunTutorHarness(ctx context.Context, config TutorHarnessConfig) (TutorHarnessReport, error) {
	models := normalizedHarnessModels(config.Models)
	if len(models) == 0 {
		return TutorHarnessReport{}, errors.New("at least one tutor model is required")
	}
	if err := config.Trajectory.Validate(config.Course); err != nil {
		return TutorHarnessReport{}, err
	}
	effort := normalizedLLMEffort(config.Effort)
	if strings.TrimSpace(config.Effort) == "" {
		effort = DefaultTutorEffort
	}
	if config.Backend == nil {
		config.Backend = CodexAppServerBackend{Bin: config.Bin, CWD: config.CWD, Logger: config.Logger}
	}
	learner := harnessLearner(config.Trajectory)
	report := TutorHarnessReport{
		Name:        config.Trajectory.Name,
		CourseID:    config.Course.ID,
		CourseTitle: config.Course.Title,
		GeneratedAt: time.Now().UTC(),
		Trajectory:  config.Trajectory,
	}
	if strings.TrimSpace(report.Name) == "" {
		report.Name = config.Course.Title + " tutor comparison"
	}
	for _, model := range models {
		config.Logger.Infof("tutor harness model start model=%s effort=%s steps=%d", model, effort, len(config.Trajectory.Steps))
		modelResult := TutorHarnessModelResult{Model: model, Effort: effort}
		for _, step := range config.Trajectory.Steps {
			if err := ctx.Err(); err != nil {
				return report, err
			}
			result := runTutorHarnessStep(ctx, config, learner, model, effort, step, report.GeneratedAt)
			modelResult.Steps = append(modelResult.Steps, result)
			if result.Error != "" {
				config.Logger.Warnf("tutor harness step failed model=%s step=%s error=%s", model, step.ID, result.Error)
			}
		}
		report.Models = append(report.Models, modelResult)
		config.Logger.Infof("tutor harness model complete model=%s", model)
	}
	return report, nil
}

func runTutorHarnessStep(ctx context.Context, config TutorHarnessConfig, learner LearnerProfile, model, effort string, step TutorTrajectoryStep, snapshotAt time.Time) TutorHarnessStepResult {
	result := TutorHarnessStepResult{StepID: step.ID, Action: step.Action, Input: step.Text}
	switch step.Action {
	case TutorHarnessAsk, TutorHarnessGeneralAsk:
		request := TutorRequest{
			Course:        config.Course,
			Learner:       learner,
			Introspection: newSnapshotTutorContextReader(learner, []Course{config.Course}, config.Trajectory.Events, snapshotAt),
			Question: TutorQuestion{
				LearnerID:   learner.LearnerID,
				CourseID:    config.Course.ID,
				SessionID:   "harness-session",
				QueueID:     "harness-queue",
				NodeID:      step.NodeID,
				ScreenIndex: step.ScreenIndex,
				Question:    step.Text,
			},
		}
		if step.Action == TutorHarnessGeneralAsk {
			request.Course = Course{}
			request.Courses = []Course{config.Course}
			request.Question.CourseID = ""
			request.Question.NodeID = ""
		} else {
			graph, _ := NewGraph(config.Course)
			request.Node = lessonOnlyNode(graph.Nodes[step.NodeID])
		}
		prompt, err := BuildTutorPrompt(request)
		if err != nil {
			result.Error = err.Error()
			return result
		}
		result.Prompt = prompt
		tutor := LLMTutor{Backend: config.Backend, Model: model, Effort: effort, Logger: config.Logger}
		answer, err := tutor.AskTutor(ctx, request)
		if err != nil {
			result.Error = err.Error()
			return result
		}
		result.Output = answer.Answer
		result.Raw = answer.AgentTrace.Raw
		result.ThreadID = answer.AgentTrace.ThreadID
		return result
	case TutorHarnessAnswer:
		node, knowledgePoint, problem, err := findProblem(config.Course, step.NodeID, step.KnowledgePointID, step.ProblemID)
		if err != nil {
			result.Error = err.Error()
			return result
		}
		capability, ok := courseCapability(config.Course, CapabilityRef{
			CourseID: config.Course.ID, ReleaseID: config.Course.ReleaseID, CapabilityID: knowledgePoint.ID,
		})
		if !ok {
			result.Error = fmt.Sprintf("knowledge point %q has no authored capability", knowledgePoint.ID)
			return result
		}
		request := AnswerEvaluationRequest{
			Course:         config.Course,
			Node:           node,
			KnowledgePoint: knowledgePoint,
			Capability:     capability,
			Problem:        problem,
			Answer:         step.Text,
			Learner:        learner,
		}
		prompt, err := BuildAnswerEvaluationPrompt(request)
		if err != nil {
			result.Error = err.Error()
			return result
		}
		result.Prompt = prompt
		evaluator := LLMAnswerEvaluator{Backend: config.Backend, Model: model, Effort: effort, CWD: config.CWD, Logger: config.Logger}
		evaluation, err := evaluator.EvaluateAnswer(ctx, request)
		if err != nil {
			result.Error = err.Error()
			return result
		}
		result.Satisfactory = boolPointer(evaluation.Satisfactory)
		result.Feedback = evaluation.Feedback
		result.Hint = evaluation.Hint
		result.Output = evaluation.Feedback
		if evaluation.Hint != "" {
			result.Output += "\n\nSocratic prompt: " + evaluation.Hint
		}
		result.Raw = evaluation.AgentTrace.Raw
		result.ThreadID = evaluation.AgentTrace.ThreadID
		return result
	default:
		result.Error = fmt.Sprintf("unknown action %q", step.Action)
		return result
	}
}

func normalizedHarnessModels(models []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(models))
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model == "" || seen[model] {
			continue
		}
		seen[model] = true
		result = append(result, model)
	}
	return result
}

func harnessLearner(trajectory TutorTrajectory) LearnerProfile {
	learnerID := trajectory.LearnerID
	if learnerID == "" {
		learnerID = "harness-learner"
	}
	learner := NewLearnerProfile(learnerID)
	if trajectory.Learner != nil {
		learner = *trajectory.Learner
		if learner.LearnerID == "" {
			learner.LearnerID = learnerID
		}
	}
	if learner.CapabilityState == nil {
		learner.CapabilityState = map[string]CapabilityState{}
	}
	if learner.ActivityProgress == nil {
		learner.ActivityProgress = map[string]ActivityProgress{}
	}
	if learner.Queues == nil {
		learner.Queues = map[ID]LessonQueue{}
	}
	if learner.Notes == nil {
		learner.Notes = map[ID][]LearnerNote{}
	}
	if learner.Metadata == nil {
		learner.Metadata = map[string]any{}
	}
	return learner
}

func boolPointer(value bool) *bool {
	return &value
}

func MarshalTutorHarnessReport(report TutorHarnessReport) ([]byte, error) {
	return json.MarshalIndent(report, "", "  ")
}

func RenderTutorHarnessHTML(report TutorHarnessReport) ([]byte, error) {
	if len(report.Models) == 0 {
		return nil, errors.New("tutor harness report has no model results")
	}
	for _, model := range report.Models {
		if len(model.Steps) != len(report.Trajectory.Steps) {
			return nil, fmt.Errorf("model %q result count does not match trajectory", model.Model)
		}
	}
	var output strings.Builder
	output.WriteString("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">")
	output.WriteString("<title>Tutor comparison · " + html.EscapeString(report.CourseTitle) + "</title><style>")
	output.WriteString(tutorHarnessCSS)
	output.WriteString("</style></head><body><header><p class=\"eyebrow\">aris.study tutor harness</p><h1>" + html.EscapeString(report.Name) + "</h1>")
	fmt.Fprintf(&output, "<p class=\"lede\">%s · %d steps · %d models · %s</p></header><main>", html.EscapeString(report.CourseTitle), len(report.Trajectory.Steps), len(report.Models), html.EscapeString(report.GeneratedAt.Format(time.RFC3339)))
	fmt.Fprintf(&output, "<section class=\"comparison\" style=\"--models:%d\"><div class=\"model-head corner\"><strong>Fixed learner input</strong><span>Aligned across models</span></div>", len(report.Models))
	for _, model := range report.Models {
		fmt.Fprintf(&output, "<div class=\"model-head\"><strong>%s</strong><span>effort: %s</span></div>", html.EscapeString(model.Model), html.EscapeString(model.Effort))
	}
	for stepIndex, step := range report.Trajectory.Steps {
		fmt.Fprintf(&output, "<article class=\"step-input\"><span class=\"step-number\">%02d</span><strong>%s</strong><small>%s</small><pre>%s</pre><dl>", stepIndex+1, html.EscapeString(step.ID), html.EscapeString(string(step.Action)), html.EscapeString(step.Text))
		if step.NodeID != "" {
			fmt.Fprintf(&output, "<dt>node</dt><dd>%s</dd>", html.EscapeString(string(step.NodeID)))
		}
		if step.ProblemID != "" {
			fmt.Fprintf(&output, "<dt>problem</dt><dd>%s</dd>", html.EscapeString(string(step.ProblemID)))
		}
		output.WriteString("</dl></article>")
		for _, model := range report.Models {
			result := model.Steps[stepIndex]
			output.WriteString("<article class=\"model-result\">")
			if result.Error != "" {
				output.WriteString("<p class=\"error\">" + html.EscapeString(result.Error) + "</p>")
			} else {
				if result.Satisfactory != nil {
					label, className := "Needs revision", "no"
					if *result.Satisfactory {
						label, className = "Satisfactory", "yes"
					}
					fmt.Fprintf(&output, "<span class=\"verdict %s\">%s</span>", className, label)
				}
				output.WriteString("<pre class=\"answer\">" + html.EscapeString(result.Output) + "</pre>")
			}
			output.WriteString("<details><summary>Prompt / raw chain</summary><div class=\"trace\">")
			if result.ThreadID != "" {
				output.WriteString("<p>thread <code>" + html.EscapeString(result.ThreadID) + "</code></p>")
			}
			output.WriteString("<h3>Prompt</h3><pre>" + html.EscapeString(result.Prompt) + "</pre><h3>Raw model output</h3><pre>" + html.EscapeString(result.Raw) + "</pre></div></details></article>")
		}
	}
	output.WriteString("</section></main></body></html>")
	return []byte(output.String()), nil
}

const tutorHarnessCSS = `
:root{color-scheme:light dark;--page:#eee8da;--paper:#fffaf0;--ink:#28251f;--muted:#6e675b;--line:#a59b89;--soft:#e3dccd;--error:#842f2b;font-family:Georgia,"Times New Roman",serif}
@media(prefers-color-scheme:dark){:root{--page:#1c1b19;--paper:#282724;--ink:#eee9df;--muted:#aaa397;--line:#69645b;--soft:#34322e;--error:#eda9a3}}
*{box-sizing:border-box}body{margin:0;background:var(--page);color:var(--ink)}header{padding:3rem clamp(1rem,4vw,4rem) 2rem;border-bottom:1px solid var(--line)}h1{max-width:18ch;margin:.2rem 0;font-size:clamp(2.2rem,6vw,5.4rem);font-weight:400;line-height:.95}.eyebrow,.lede,.model-head span,.step-input small{font-family:ui-monospace,SFMono-Regular,Consolas,monospace}.eyebrow{text-transform:uppercase;letter-spacing:.12em;font-size:.7rem}.lede{color:var(--muted);font-size:.75rem}main{padding:1rem;overflow:auto}.comparison{display:grid;grid-template-columns:260px repeat(var(--models,2),minmax(360px,1fr));min-width:max-content;border-top:1px solid var(--line);border-left:1px solid var(--line)}.model-head,.step-input,.model-result{min-width:0;padding:1rem;border-right:1px solid var(--line);border-bottom:1px solid var(--line);background:var(--paper)}.model-head{position:sticky;z-index:2;top:0;display:grid;gap:.25rem;background:var(--soft)}.model-head strong{font-size:1rem}.model-head span{color:var(--muted);font-size:.65rem}.corner{left:0;z-index:3}.step-input{position:sticky;left:0;z-index:1}.step-input strong,.step-input small{display:block;margin-left:2.4rem}.step-input small{margin-top:.25rem;color:var(--muted);font-size:.65rem;text-transform:uppercase}.step-number{float:left;font-size:1.5rem;color:var(--muted)}pre{max-width:100%;margin:.8rem 0 0;overflow:auto;white-space:pre-wrap;overflow-wrap:anywhere;font:inherit;line-height:1.55}.step-input pre{font-size:.9rem}.step-input dl{display:grid;grid-template-columns:auto 1fr;gap:.2rem .5rem;margin:1rem 0 0;font: .65rem ui-monospace,SFMono-Regular,Consolas,monospace;color:var(--muted)}.step-input dd{margin:0}.model-result{min-height:220px}.answer{font-size:1rem}.verdict{display:inline-block;padding:.25rem .45rem;border:1px solid currentColor;font:700 .62rem ui-monospace,SFMono-Regular,Consolas,monospace;text-transform:uppercase}.verdict.yes{color:var(--ink)}.verdict.no{color:var(--error)}.error{padding:.7rem;border:1px solid var(--error);color:var(--error)}details{margin-top:1.3rem;border-top:1px dotted var(--line);font-family:ui-monospace,SFMono-Regular,Consolas,monospace;font-size:.68rem}summary{padding:.7rem 0;cursor:pointer;color:var(--muted)}.trace h3{margin:1rem 0 .3rem;text-transform:uppercase;font-size:.65rem}.trace pre{max-height:420px;padding:.7rem;background:var(--soft);font-size:.68rem}.trace p{color:var(--muted)}code{font:inherit}@media(max-width:760px){main{padding:.5rem}.comparison{grid-template-columns:210px repeat(var(--models,2),minmax(320px,85vw))}}
`
