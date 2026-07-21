import { expect, test } from "@playwright/test";

test("a tutor-set enrollment goal fills the form and can be used without being overwritten", async ({ page }) => {
  const course = {
    id: "compiler",
    title: "Compiler course",
    source: "Test course",
    description: "Learn a small compilation pipeline.",
    nodes: [{ id: "compiler-root", title: "Compiler stages" }],
    capabilities: [],
  };
  const tutorGoal = {
    id: "goal-tutor",
    title: "Trace a compiler pipeline from source to generated code",
    course_ids: [course.id],
    target_capabilities: [],
    priority: 3,
  };
  let contract = {
    version: 1,
    weekly_minutes: 120,
    default_session_minutes: 20,
    goals: [],
  };
  const profile = {
    learner_id: "learner",
    capability_state: {},
    placement_hypotheses: {},
    activity_progress: {},
    queues: {},
    diagnostics: {},
    remediations: {},
    rewards: {},
    metadata: {},
    onboarding: { completed: true, completed_at: "2026-07-20T12:00:00Z" },
  };
  const work = {
    queue: { id: "queue", course_id: course.id, session_id: "session", items: [{ type: "lesson", node_id: "compiler-root" }] },
    item: { type: "lesson", node_id: "compiler-root" },
    node: {
      id: "compiler-root",
      title: "Compiler stages",
      knowledge_points: [{
        id: "pipeline",
        title: "The pipeline",
        exposition: "A compiler passes a sequence of explicit artifacts between stages.",
        problems: [],
      }],
    },
    position: { queue_id: "queue", node_id: "compiler-root", screen_index: 0, completed_problems: [] },
  };
  let tutorRequest = null;
  let contractUpdateRequests = 0;

  await page.route("**/*", async (route) => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    if (pathname === "/auth/session") {
      await route.fulfill({ json: { username: "learner", learner_id: "learner", onboarding_required: false } });
      return;
    }
    if (pathname === "/catalog") {
      await route.fulfill({ json: [course] });
      return;
    }
    if (pathname === "/runtime-config") {
      await route.fulfill({ json: {} });
      return;
    }
    if (pathname === "/learners/learner") {
      await route.fulfill({ json: profile });
      return;
    }
    if (pathname === "/learners/learner/learning-contract") {
      if (request.method() === "PUT") {
        contractUpdateRequests += 1;
        contract = { ...contract, ...request.postDataJSON(), version: contract.version + 1 };
      }
      await route.fulfill({ json: contract });
      return;
    }
    if (pathname === "/learners/learner/ask") {
      tutorRequest = request.postDataJSON();
      contract = { ...contract, version: contract.version + 1, goals: [tutorGoal] };
      await route.fulfill({ json: {
        answer: "I set that as your compiler-course goal.",
        tutor: "test-tutor",
        learning_contract: contract,
      } });
      return;
    }
    if (pathname === "/learners/learner/today") {
      await route.fulfill({ json: { items: [], alternatives: [] } });
      return;
    }
    if (pathname === "/learners/learner/weekly-outlook") {
      await route.fulfill({ json: {} });
      return;
    }
    if (pathname === "/activities") {
      await route.fulfill({ json: { activities: [] } });
      return;
    }
    if (pathname === "/learners/learner/activity-attempts") {
      await route.fulfill({ json: { attempts: [] } });
      return;
    }
    if (pathname === "/works") {
      await route.fulfill({ json: { works: [] } });
      return;
    }
    if (pathname === "/reading-guides") {
      await route.fulfill({ json: { reading_guides: [] } });
      return;
    }
    if (pathname === "/learners/learner/reading-recommendations") {
      await route.fulfill({ json: {} });
      return;
    }
    if (pathname === "/learners/learner/courses/compiler/next") {
      await route.fulfill({ json: work });
      return;
    }
    await route.continue();
  });

  await page.goto("/");
  await page.getByRole("button", { name: /Compiler course/ }).click();
  const enrollment = page.locator(".enrollment-main");
  await expect(enrollment).toBeVisible();

  const tutorInput = enrollment.getByLabel("Ask a general question");
  await tutorInput.fill("Please set that as my learning goal.");
  await tutorInput.press("Enter");

  await expect(enrollment.getByText("Goal saved", { exact: true })).toBeVisible();
  await expect(enrollment.getByText("Goal set for this course", { exact: true })).toBeVisible();
  await expect(enrollment.getByLabel("What do you want this course to help you do?")).toHaveValue(tutorGoal.title);
  expect(tutorRequest).toMatchObject({ question: "Please set that as my learning goal.", goal_course_id: course.id });

  await enrollment.getByRole("button", { name: "Undo", exact: true }).click();
  await expect(enrollment.getByText("Goal change undone", { exact: true })).toBeVisible();
  await expect(enrollment.getByLabel("What do you want this course to help you do?")).toHaveValue("");
  expect(contractUpdateRequests).toBe(1);

  await tutorInput.fill("Please set that as my learning goal.");
  await tutorInput.press("Enter");
  await expect(enrollment.getByText("Goal saved", { exact: true })).toBeVisible();
  await expect(enrollment.getByLabel("What do you want this course to help you do?")).toHaveValue(tutorGoal.title);

  await enrollment.getByRole("button", { name: "Begin course" }).click();
  await expect(page.getByText("A compiler passes a sequence of explicit artifacts between stages.")).toBeVisible();
  expect(contractUpdateRequests).toBe(1);
});
