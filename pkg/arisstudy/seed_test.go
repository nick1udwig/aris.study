package arisstudy

import "fmt"

// MathAcademyWayCourse is the in-memory content fixture. writeTestCourse adds
// the explicit release contract used by runtime course files.
func MathAcademyWayCourse() Course {
	course := Course{
		ID:          "tmaw",
		Title:       "The Math Academy Way",
		Description: "A graphified course on the learning-science and system-design principles motivating aris.study.",
		Source:      "the-math-academy-way.md",
		Nodes: []LessonNode{
			lesson("active-learning", "Active Learning", "Learning must require the learner to retrieve, decide, and solve, not merely follow along.", []KnowledgePoint{
				withProblems(kp("active-learning-core", "Active learning over passive fluency", "Passive fluency can feel productive while leaving little durable memory. Active problem solving forces retrieval and exposes what is actually known.", "After reading a short explanation of retrieval practice, a learner closes the reference and explains the idea in their own words.", []string{
					"Why can following along with an explanation create an illusion of learning?",
					"Write one active task that would test whether a learner understood a paragraph they just read.",
				}), []Problem{
					{
						ID:     "active-learning-core-mc1",
						Type:   ProblemMultipleChoice,
						Prompt: "Which activity best demonstrates active learning?",
						Choices: []Choice{
							{ID: "A", Text: "Rereading a paragraph until it feels familiar."},
							{ID: "B", Text: "Closing the reference and explaining the idea from memory."},
							{ID: "C", Text: "Watching a lecture without pausing."},
						},
						CorrectAnswer: "B",
						Rubric:        "The answer should identify retrieval or problem solving rather than passive exposure.",
					},
					{
						ID:           "active-learning-core-written1",
						Type:         ProblemWritten,
						Prompt:       "Write one active task that would test whether a learner understood a paragraph they just read.",
						Rubric:       "A satisfactory answer gives a concrete task requiring retrieval, explanation, classification, prediction, or problem solving without simply looking back.",
						SampleAnswer: "Ask the learner to close the text and explain the main claim in their own words, then apply it to a new example.",
					},
				}),
			}, "learning-science", "retrieval"),
			lesson("direct-instruction", "Direct Instruction", "Beginners learn efficiently from clear guidance before unguided exploration.", []KnowledgePoint{
				withProblems(kp("direct-instruction-core", "Guidance before exploration", "When a learner lacks schemas, fully unguided discovery can overload working memory. Short, explicit instruction gives a starting structure for productive practice.", "Before asking for proofs, a tutor demonstrates how to unpack a definition and check a simple example.", []string{
					"When is unguided exploration most likely to become an undesirable difficulty?",
					"Give a one-sentence explanation followed by a tiny practice task for a beginner learning prerequisites.",
				}), []Problem{
					{
						ID:     "direct-instruction-core-mc1",
						Type:   ProblemMultipleChoice,
						Prompt: "When is unguided exploration most likely to overload a learner?",
						Choices: []Choice{
							{ID: "A", Text: "When the learner lacks the schemas needed to reason through the task."},
							{ID: "B", Text: "When the learner has already mastered all prerequisites."},
							{ID: "C", Text: "When the task is an easy review of old material."},
						},
						CorrectAnswer: "A",
						Rubric:        "The answer should point to missing schemas or insufficient prerequisite knowledge.",
					},
				}),
			}, "instruction"),
			lesson("deliberate-practice", "Deliberate Practice", "Practice should target specific weaknesses with effortful repetition and feedback.", []KnowledgePoint{
				kp("deliberate-practice-core", "Targeted effort with feedback", "Deliberate practice is selected to improve a specific aspect of performance. It is not mindless volume; feedback and adjustment matter.", "A learner repeatedly misses problems involving negative signs, so the tutor assigns a short set that isolates sign handling.", []string{
					"How does deliberate practice differ from simply doing many easy problems?",
					"Name a signal that a practice set is too broad to be deliberate.",
				}),
			}, "practice"),
			lesson("mastery-learning", "Mastery Learning", "New lessons should unlock only after prerequisite mastery is demonstrated.", []KnowledgePoint{
				kp("mastery-learning-core", "Prerequisites gate advancement", "A learner should not be pushed into advanced material while prerequisite gaps remain. Mastery is inferred from demonstrated performance, not self-report.", "A course graph unlocks derivatives only after limits and relevant algebra skills are mastered.", []string{
					"Why is self-reported mastery weaker evidence than task performance?",
					"What should a tutor do when a learner wants advanced material but lacks a prerequisite?",
				}, "active-learning"),
			}, "graph", "state"),
			lesson("knowledge-graph", "Knowledge Graph", "The course is represented as small lessons connected by prerequisite, association, and encompassing edges.", []KnowledgePoint{
				kp("knowledge-graph-core", "Graph as curriculum truth", "A graph can encode which concepts unlock other concepts, which concepts are related, and which advanced tasks implicitly practice earlier tasks.", "A node for multiplying two-digit numbers depends on one-digit multiplication and encompasses some earlier arithmetic practice.", []string{
					"What does a prerequisite edge mean in a course graph?",
					"What extra information can an encompassing edge provide beyond a prerequisite edge?",
				}, "mastery-learning"),
			}, "graph"),
			lesson("knowledge-frontier", "Knowledge Frontier", "The frontier is the set of not-yet-ready activities whose exact capability requirements meet their authored levels.", []KnowledgePoint{
				kp("knowledge-frontier-core", "Capability-derived activity boundary", "In a prerequisite graph, an activity is on the frontier when its targets are not ready and every required capability meets the edge's authored minimum level. Screen position and activity completion do not substitute for those levels.", "If activity B and C each require capability A at ready-to-layer, and A has qualifying evidence while B and C do not, B and C are frontier candidates.", []string{
					"Compute the frontier for a graph where capability A is ready-to-layer and activities B and C require A.",
					"Why should the tutor usually select new lessons from the frontier?",
				}, "knowledge-graph"),
			}, "graph", "state"),
			lesson("cognitive-load", "Minimizing Cognitive Load", "Lessons should be small enough to fit working memory and avoid overload.", []KnowledgePoint{
				kp("cognitive-load-core", "Small steps prevent overload", "Working memory is limited. Instruction should split complex skills into small steps and use worked examples before independent practice.", "A tutor teaches exponent rules first with one tiny worked example, then one similar problem, before introducing negative bases.", []string{
					"Why does a large instructional leap slow learning?",
					"Rewrite a broad lesson goal as two smaller knowledge points.",
				}, "direct-instruction"),
			}, "working-memory"),
			lesson("automaticity", "Developing Automaticity", "Foundational skills must become fast and reliable so they stop consuming working memory.", []KnowledgePoint{
				kp("automaticity-core", "Fluency frees attention", "A skill that requires conscious effort occupies working memory. Automaticity frees capacity for higher-level reasoning.", "A learner who instantly knows multiplication facts can focus on exponent structure instead of recalculating every substep.", []string{
					"How can weak automaticity in a prerequisite make a new lesson feel impossible?",
					"Name one way a tutor can detect that a prerequisite is familiar but not automatic.",
				}, "cognitive-load"),
			}, "working-memory", "practice"),
			lesson("layering", "Layering", "New knowledge should build on mastered knowledge to deepen connections and reinforce prerequisites.", []KnowledgePoint{
				kp("layering-core", "Learning by building upward", "When new lessons use earlier concepts, the learner strengthens old knowledge while acquiring new knowledge. This creates efficient reinforcement.", "A lesson on exponent expressions strengthens multiplication while teaching exponent notation.", []string{
					"Why can learning a new concept also review an older one?",
					"Give an example of a later topic that layers on an earlier prerequisite.",
				}, "knowledge-graph"),
			}, "graph", "review"),
			lesson("non-interference", "Non-Interference", "Avoid teaching highly similar new concepts back-to-back when spacing can reduce confusion.", []KnowledgePoint{
				kp("non-interference-core", "Spacing similar concepts", "Closely related concepts can interfere with each other's recall if learned together without contrast or spacing. The queue should mix dissimilar new topics when possible.", "A tutor alternates between graph-frontier concepts and review scheduling rather than teaching three similar spacing concepts consecutively.", []string{
					"What is the risk of teaching two very similar procedures back-to-back?",
					"How can a lesson queue reduce associative interference?",
				}, "knowledge-frontier"),
			}, "queue", "practice"),
			lesson("spaced-repetition", "Spaced Repetition", "Reviews should be scheduled after delays so recall is restored and strengthened over time.", []KnowledgePoint{
				kp("spaced-repetition-core", "Timed retrieval over cramming", "A successful review after spacing extends future retention more efficiently than immediate massed repetition.", "A learner who masters a lesson today receives a short review later, then longer-delay reviews after successful retrieval.", []string{
					"Why is no review wasteful for long-term retention?",
					"Why can too much review also waste learner time?",
				}, "active-learning"),
			}, "review"),
			lesson("interleaving", "Interleaving", "Review should mix problem types after the learner has enough foundation to overcome the difficulty.", []KnowledgePoint{
				kp("interleaving-core", "Mixed practice after initial learning", "Blocked practice can help initial acquisition, but reviews become more efficient when mixed across topics. Mixed practice improves selecting the right method.", "A review set includes one graph question, one frontier question, and one review scheduling question.", []string{
					"Why can blocked practice look better during practice but worse later?",
					"When is interleaving an undesirable difficulty?",
				}, "spaced-repetition", "non-interference"),
			}, "review", "practice"),
			lesson("testing-effect", "Retrieval Practice", "Testing is a learning activity because recall strengthens memory more than rereading.", []KnowledgePoint{
				kp("testing-effect-core", "Recall beats rereading", "The tutor should ask learners to retrieve before showing references, while still offering help when they are genuinely stuck.", "Instead of rereading the frontier definition, the learner computes a frontier from a small graph.", []string{
					"Why should a review question ask for recall before reference?",
					"What should happen if a learner cannot retrieve after a serious attempt?",
				}, "spaced-repetition"),
			}, "retrieval", "review"),
			lesson("targeted-remediation", "Targeted Remediation", "Repeated failure should trigger practice on the key prerequisites most directly involved.", []KnowledgePoint{
				kp("targeted-remediation-core", "Repair the local prerequisite gap", "If a learner fails twice at the same knowledge point, the system should assign remedial review on the key prerequisites for that point.", "A learner understands exponents but repeatedly misses negative multiplication, so the tutor reviews multiplying negative numbers.", []string{
					"Why is targeted remediation better than restarting a whole course unit?",
					"What evidence suggests a key prerequisite should be reviewed?",
				}, "mastery-learning", "knowledge-graph"),
			}, "state", "review"),
			lesson("repetition-compression", "Repetition Compression", "Use encompassing edges to choose fewer tasks that cover more due reviews.", []KnowledgePoint{
				kp("repetition-compression-core", "One task can review many concepts", "If an advanced task fully encompasses earlier concepts, completing it can count as review for those earlier concepts. This keeps learning time focused on progress.", "A queue chooses a frontier lesson that also practices an older due prerequisite, avoiding a separate explicit review.", []string{
					"How can an encompassing edge reduce the number of explicit reviews?",
					"What danger appears if the system ignores valid mapped partial practice?",
				}, "spaced-repetition", "layering"),
			}, "review", "graph"),
			lesson("lesson-queue", "Lesson Queue", "The tutor agent maintains a seeded queue of next tasks, balancing frontier lessons, reviews, and remediation.", []KnowledgePoint{
				kp("lesson-queue-core", "Agent-managed task selection", "A session logs its seed. The tutor planner uses graph frontier, due reviews, learner state, and learning rules to produce the next queue. The backend validates and logs the result.", "For seed 42, the tutor chooses one frontier lesson, then a due review that cannot be compressed by another lesson.", []string{
					"Why should the seed be logged at session start?",
					"What should invalidate and recompute a queue?",
				}, "knowledge-frontier", "repetition-compression", "non-interference"),
			}, "queue", "agent"),
			lesson("learner-state", "Learner State and Action Logs", "Learner state is reconstructed from logged actions so debugging and consistency checks can replay history.", []KnowledgePoint{
				kp("learner-state-core", "Event log as source of truth", "Every meaningful action is appended to a log. The current profile projects criterion evidence into capability levels and clocks while keeping placement, activity progress, notes, and queues separate.", "A developer replays all events for learner A and reconstructs the same capability frontier and review schedule seen in the app.", []string{
					"Why should state be reconstructable from an action log?",
					"What learner-state field is especially useful for frontier computation?",
				}, "lesson-queue"),
			}, "state", "debugging"),
		},
	}
	course.CapabilityEdges = testNodeEdges(course.ID, []Edge{
		pre("active-learning", "mastery-learning"),
		pre("active-learning", "spaced-repetition"),
		pre("direct-instruction", "cognitive-load"),
		pre("direct-instruction", "deliberate-practice"),
		pre("deliberate-practice", "mastery-learning"),
		pre("mastery-learning", "knowledge-graph"),
		pre("knowledge-graph", "knowledge-frontier"),
		pre("knowledge-graph", "layering"),
		pre("knowledge-frontier", "non-interference"),
		pre("cognitive-load", "automaticity"),
		pre("spaced-repetition", "interleaving"),
		pre("spaced-repetition", "testing-effect"),
		pre("spaced-repetition", "repetition-compression"),
		pre("layering", "repetition-compression"),
		pre("mastery-learning", "targeted-remediation"),
		pre("knowledge-graph", "targeted-remediation"),
		pre("knowledge-frontier", "lesson-queue"),
		pre("non-interference", "lesson-queue"),
		pre("repetition-compression", "lesson-queue"),
		pre("lesson-queue", "learner-state"),
		assoc("interleaving", "non-interference", "similar scheduling principles"),
		assoc("testing-effect", "active-learning", "retrieval is an active learning mechanism"),
		assoc("automaticity", "cognitive-load", "automaticity lowers cognitive load"),
		encompass("lesson-queue", "knowledge-frontier", 0.7),
		encompass("lesson-queue", "non-interference", 0.5),
		encompass("repetition-compression", "spaced-repetition", 0.8),
		encompass("repetition-compression", "layering", 0.8),
		encompass("testing-effect", "active-learning", 0.6),
		encompass("learner-state", "lesson-queue", 0.5),
	})
	return finalizeTestCourse(course, "tmaw@test")
}

func lesson(id, title, summary string, points []KnowledgePoint, tags ...string) LessonNode {
	return LessonNode{ID: ID(id), Title: title, Summary: summary, KnowledgePoints: points, Tags: tags}
}

func kp(id, title, exposition, example string, questions []string, prereqs ...string) KnowledgePoint {
	out := KnowledgePoint{ID: ID(id), Title: title, Exposition: exposition, Example: example}
	for i, question := range questions {
		out.Problems = append(out.Problems, Problem{
			ID:                ID(fmt.Sprintf("%s-q%d", id, i+1)),
			Type:              ProblemWritten,
			Prompt:            question,
			Rubric:            "A satisfactory answer should directly answer the prompt using the knowledge point's exposition and example.",
			ReservedForReview: testProblemReservation(false),
		})
	}
	out.Problems = addTestReviewProblems(out.ID, out.Problems)
	for _, prereq := range prereqs {
		out.KeyPrerequisites = append(out.KeyPrerequisites, CapabilityRef{CourseID: "tmaw", CapabilityID: ID(prereq)})
	}
	return out
}

func withProblems(kp KnowledgePoint, problems []Problem) KnowledgePoint {
	for index := range problems {
		problems[index].ReservedForReview = testProblemReservation(false)
	}
	kp.Problems = addTestReviewProblems(kp.ID, problems)
	return kp
}

func addTestReviewProblems(knowledgePointID ID, problems []Problem) []Problem {
	if len(problems) == 0 {
		return problems
	}
	reviewCount := len(problems)
	if reviewCount > 2 {
		reviewCount = 2
	}
	originalCount := len(problems)
	for index := originalCount - reviewCount; index < originalCount; index++ {
		review := problems[index]
		review.ID = ID(fmt.Sprintf("%s-review-%d", knowledgePointID, index-(originalCount-reviewCount)+1))
		review.ReservedForReview = testProblemReservation(true)
		problems = append(problems, review)
	}
	return problems
}

func testProblemReservation(value bool) *bool {
	return &value
}

func pre(from, to string) Edge {
	return Edge{From: ID(from), To: ID(to), Kind: EdgePrerequisite, Weight: 1}
}

func assoc(from, to, label string) Edge {
	return Edge{From: ID(from), To: ID(to), Kind: EdgeAssociation, Weight: 1, Metadata: map[string]any{"label": label}}
}

func encompass(from, to string, weight float64) Edge {
	return Edge{From: ID(from), To: ID(to), Kind: EdgeEncompassing, Weight: weight}
}

func testNodeEdges(courseID ID, edges []Edge) []CapabilityEdge {
	result := make([]CapabilityEdge, 0, len(edges))
	for _, edge := range edges {
		minimum := CapabilityLevel("")
		if edge.Kind == EdgePrerequisite {
			minimum = CapabilityReadyToLayer
		}
		result = append(result, CapabilityEdge{
			From: CapabilityRef{CourseID: courseID, CapabilityID: edge.From},
			To:   CapabilityRef{CourseID: courseID, CapabilityID: edge.To},
			Kind: edge.Kind, MinimumLevel: minimum, Weight: edge.Weight, Metadata: edge.Metadata,
		})
	}
	return result
}
