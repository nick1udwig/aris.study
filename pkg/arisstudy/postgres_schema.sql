CREATE TABLE learners (
    id TEXT PRIMARY KEY,
    created_at TEXT NOT NULL,
    interests_json TEXT NOT NULL DEFAULT '[]',
    constraints_json TEXT NOT NULL DEFAULT '[]',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    planning_revision BIGINT NOT NULL DEFAULT 0,
    learning_state_json TEXT NOT NULL DEFAULT '{}',
    tenant_id TEXT NOT NULL DEFAULT 'default',
    aggregate_version BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE events (
    id TEXT PRIMARY KEY,
    event_type TEXT NOT NULL,
    occurred_at TEXT NOT NULL,
    learner_id TEXT NOT NULL DEFAULT '',
    course_id TEXT NOT NULL DEFAULT '',
    session_id TEXT NOT NULL DEFAULT '',
    node_id TEXT NOT NULL DEFAULT '',
    payload_json TEXT NOT NULL DEFAULT '{}',
    operation_id TEXT NOT NULL DEFAULT '',
    learner_sequence BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    course_id TEXT NOT NULL,
    seed BIGINT NOT NULL,
    started_at TEXT NOT NULL,
    release_id TEXT NOT NULL DEFAULT ''
);

CREATE TABLE lesson_queues (
    learner_id TEXT NOT NULL,
    course_id TEXT NOT NULL,
    queue_id TEXT NOT NULL UNIQUE,
    session_id TEXT NOT NULL,
    seed BIGINT NOT NULL,
    created_at TEXT NOT NULL,
    trace_provider TEXT NOT NULL DEFAULT '',
    trace_thread_id TEXT NOT NULL DEFAULT '',
    trace_turn_id TEXT NOT NULL DEFAULT '',
    trace_prompt TEXT NOT NULL DEFAULT '',
    trace_raw TEXT NOT NULL DEFAULT '',
    trace_at TEXT NOT NULL DEFAULT '',
    release_id TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (learner_id, course_id),
    FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
);

CREATE TABLE queue_items (
    learner_id TEXT NOT NULL,
    course_id TEXT NOT NULL,
    position INTEGER NOT NULL,
    item_type TEXT NOT NULL,
    node_id TEXT NOT NULL,
    reason TEXT NOT NULL,
    review_of_json TEXT NOT NULL DEFAULT '[]',
    agent_rank INTEGER NOT NULL DEFAULT 0,
    debug_force INTEGER NOT NULL DEFAULT 0,
    remediation_id TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (learner_id, course_id, position),
    FOREIGN KEY (learner_id, course_id)
        REFERENCES lesson_queues(learner_id, course_id) ON DELETE CASCADE
);

CREATE TABLE learner_notes (
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    node_id TEXT NOT NULL,
    note_order INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    source TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL,
    PRIMARY KEY (learner_id, node_id, note_order)
);

CREATE TABLE problem_attempts (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL UNIQUE REFERENCES events(id) ON DELETE CASCADE,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    course_id TEXT NOT NULL,
    session_id TEXT NOT NULL DEFAULT '',
    queue_id TEXT NOT NULL DEFAULT '',
    node_id TEXT NOT NULL,
    knowledge_point_id TEXT NOT NULL,
    problem_id TEXT NOT NULL,
    answer TEXT NOT NULL,
    satisfactory INTEGER NOT NULL,
    feedback TEXT NOT NULL DEFAULT '',
    hint TEXT NOT NULL DEFAULT '',
    evaluator TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    duration_ms BIGINT NOT NULL DEFAULT 0,
    content_version TEXT NOT NULL DEFAULT '',
    practice_mode TEXT NOT NULL DEFAULT '',
    operation_id TEXT NOT NULL DEFAULT '',
    release_id TEXT NOT NULL DEFAULT ''
);

CREATE TABLE tutor_chats (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL UNIQUE REFERENCES events(id) ON DELETE CASCADE,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    course_id TEXT NOT NULL DEFAULT '',
    session_id TEXT NOT NULL DEFAULT '',
    queue_id TEXT NOT NULL DEFAULT '',
    node_id TEXT NOT NULL DEFAULT '',
    knowledge_point_id TEXT NOT NULL DEFAULT '',
    problem_id TEXT NOT NULL DEFAULT '',
    screen_index INTEGER NOT NULL DEFAULT 0,
    learner_message TEXT NOT NULL,
    tutor_message TEXT NOT NULL,
    provider TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    content_version TEXT NOT NULL DEFAULT ''
);

CREATE TABLE content_reports (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL UNIQUE REFERENCES events(id) ON DELETE CASCADE,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    course_id TEXT NOT NULL,
    session_id TEXT NOT NULL DEFAULT '',
    queue_id TEXT NOT NULL DEFAULT '',
    node_id TEXT NOT NULL,
    knowledge_point_id TEXT NOT NULL DEFAULT '',
    problem_id TEXT NOT NULL DEFAULT '',
    screen_index INTEGER NOT NULL DEFAULT 0,
    page_kind TEXT NOT NULL,
    message TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'open',
    created_at TEXT NOT NULL,
    content_version TEXT NOT NULL DEFAULT '',
    resolution TEXT NOT NULL DEFAULT '',
    resolved_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE idempotency_records (
    scope TEXT NOT NULL,
    idempotency_key TEXT NOT NULL,
    request_hash TEXT NOT NULL,
    claim_token TEXT NOT NULL DEFAULT '',
    state TEXT NOT NULL CHECK (state IN ('pending', 'committed', 'completed')),
    status_code INTEGER NOT NULL DEFAULT 0,
    response_headers_json TEXT NOT NULL DEFAULT '{}',
    response_body BYTEA NOT NULL DEFAULT ''::bytea,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (scope, idempotency_key)
);

CREATE TABLE assistance_events (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL UNIQUE REFERENCES events(id) ON DELETE CASCADE,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    course_id TEXT NOT NULL,
    session_id TEXT NOT NULL DEFAULT '',
    queue_id TEXT NOT NULL,
    node_id TEXT NOT NULL,
    knowledge_point_id TEXT NOT NULL DEFAULT '',
    problem_id TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL,
    level INTEGER NOT NULL CHECK (level BETWEEN 1 AND 5),
    target TEXT NOT NULL DEFAULT '',
    content_revealed INTEGER NOT NULL DEFAULT 0,
    actor TEXT NOT NULL,
    content_version TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE TABLE capability_observations (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    observation_index INTEGER NOT NULL,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    course_id TEXT NOT NULL,
    release_id TEXT NOT NULL,
    capability_id TEXT NOT NULL,
    rollup_course_id TEXT NOT NULL,
    rollup_node_id TEXT NOT NULL,
    criterion TEXT NOT NULL,
    outcome TEXT NOT NULL,
    score DOUBLE PRECISION NOT NULL,
    criterion_feedback TEXT NOT NULL DEFAULT '',
    activity_id TEXT NOT NULL,
    activity_version TEXT NOT NULL,
    content_version TEXT NOT NULL,
    independent INTEGER NOT NULL,
    assistance_cost INTEGER NOT NULL,
    retrieval_delay_hours DOUBLE PRECISION NOT NULL,
    novelty TEXT NOT NULL,
    fresh INTEGER NOT NULL,
    latency_ms BIGINT NOT NULL,
    assessor TEXT NOT NULL,
    assessor_confidence DOUBLE PRECISION NOT NULL,
    ambiguous INTEGER NOT NULL,
    abstained INTEGER NOT NULL,
    policy_version TEXT NOT NULL,
    eligible INTEGER NOT NULL,
    observed_at TEXT NOT NULL,
    context TEXT NOT NULL DEFAULT 'scaffolded_practice',
    required_criteria_json TEXT NOT NULL DEFAULT '[]',
    evidence_policy_json TEXT NOT NULL DEFAULT '{}',
    coverage_weight DOUBLE PRECISION NOT NULL DEFAULT 1,
    UNIQUE (event_id, observation_index)
);

CREATE TABLE works (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    creator TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    subjects_json TEXT NOT NULL DEFAULT '[]',
    created_at TEXT NOT NULL
);

CREATE TABLE editions (
    id TEXT PRIMARY KEY,
    work_id TEXT NOT NULL REFERENCES works(id) ON DELETE RESTRICT,
    title TEXT NOT NULL,
    language TEXT NOT NULL DEFAULT '',
    publication_label TEXT NOT NULL DEFAULT '',
    rights_status TEXT NOT NULL CHECK (rights_status IN ('public_domain', 'licensed', 'rights_cleared', 'restricted')),
    rights_note TEXT NOT NULL DEFAULT '',
    source_url TEXT NOT NULL DEFAULT '',
    content_hash TEXT NOT NULL,
    version TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE segments (
    id TEXT PRIMARY KEY,
    edition_id TEXT NOT NULL REFERENCES editions(id) ON DELETE RESTRICT,
    parent_id TEXT NOT NULL DEFAULT '',
    ordinal INTEGER NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    stable_locator TEXT NOT NULL,
    body TEXT NOT NULL,
    spoiler_level INTEGER NOT NULL DEFAULT 0,
    content_hash TEXT NOT NULL,
    created_at TEXT NOT NULL,
    UNIQUE (edition_id, stable_locator)
);

CREATE TABLE source_packets (
    id TEXT PRIMARY KEY,
    edition_id TEXT NOT NULL REFERENCES editions(id) ON DELETE RESTRICT,
    title TEXT NOT NULL,
    version TEXT NOT NULL,
    instructions TEXT NOT NULL DEFAULT '',
    citation_style TEXT NOT NULL DEFAULT '',
    closed_book INTEGER NOT NULL DEFAULT 0,
    fingerprint TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE source_packet_segments (
    packet_id TEXT NOT NULL REFERENCES source_packets(id) ON DELETE RESTRICT,
    segment_id TEXT NOT NULL REFERENCES segments(id) ON DELETE RESTRICT,
    visibility TEXT NOT NULL CHECK (visibility IN ('allowed', 'withheld')),
    position INTEGER NOT NULL,
    PRIMARY KEY (packet_id, segment_id)
);

CREATE TABLE activity_definitions (
    id TEXT NOT NULL,
    version TEXT NOT NULL,
    kind TEXT NOT NULL,
    title TEXT NOT NULL,
    instructions TEXT NOT NULL DEFAULT '',
    course_id TEXT NOT NULL DEFAULT '',
    release_id TEXT NOT NULL DEFAULT '',
    node_id TEXT NOT NULL DEFAULT '',
    capability_targets_json TEXT NOT NULL DEFAULT '[]',
    stages_json TEXT NOT NULL,
    source_packet_id TEXT NOT NULL DEFAULT '',
    support_policy_json TEXT NOT NULL,
    rubric_json TEXT NOT NULL DEFAULT 'null',
    estimated_minutes INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    PRIMARY KEY (id, version)
);

CREATE TABLE activity_attempts (
    id TEXT PRIMARY KEY,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    activity_id TEXT NOT NULL,
    activity_version TEXT NOT NULL,
    definition_json TEXT NOT NULL,
    course_id TEXT NOT NULL DEFAULT '',
    session_id TEXT NOT NULL DEFAULT '',
    source_packet_id TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('active', 'completed', 'abandoned')),
    current_stage_index INTEGER NOT NULL DEFAULT 0,
    assistance_cost INTEGER NOT NULL DEFAULT 0,
    started_at TEXT NOT NULL,
    completed_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE activity_stage_submissions (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL UNIQUE REFERENCES events(id) ON DELETE CASCADE,
    attempt_id TEXT NOT NULL REFERENCES activity_attempts(id) ON DELETE CASCADE,
    stage_id TEXT NOT NULL,
    response TEXT NOT NULL DEFAULT '',
    artifact_revision_id TEXT NOT NULL DEFAULT '',
    dialogue_id TEXT NOT NULL DEFAULT '',
    assistance_cost INTEGER NOT NULL DEFAULT 0,
    submitted_at TEXT NOT NULL,
    duration_ms BIGINT NOT NULL DEFAULT 0,
    citations_json TEXT NOT NULL DEFAULT '[]'
);

CREATE TABLE artifacts (
    id TEXT PRIMARY KEY,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    attempt_id TEXT NOT NULL REFERENCES activity_attempts(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    title TEXT NOT NULL,
    current_revision_id TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE artifact_revisions (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL UNIQUE REFERENCES events(id) ON DELETE CASCADE,
    artifact_id TEXT NOT NULL REFERENCES artifacts(id) ON DELETE CASCADE,
    parent_revision_id TEXT NOT NULL DEFAULT '',
    stage_id TEXT NOT NULL DEFAULT '',
    body TEXT NOT NULL,
    citations_json TEXT NOT NULL DEFAULT '[]',
    content_hash TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE dialogue_sessions (
    id TEXT PRIMARY KEY,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    attempt_id TEXT NOT NULL DEFAULT '',
    source_packet_id TEXT NOT NULL DEFAULT '',
    mode TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'closed')),
    created_at TEXT NOT NULL,
    closed_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE dialogue_turns (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL UNIQUE REFERENCES events(id) ON DELETE CASCADE,
    dialogue_id TEXT NOT NULL REFERENCES dialogue_sessions(id) ON DELETE CASCADE,
    role TEXT NOT NULL CHECK (role IN ('learner', 'tutor', 'system')),
    content TEXT NOT NULL,
    citations_json TEXT NOT NULL DEFAULT '[]',
    created_at TEXT NOT NULL
);

CREATE TABLE assessment_jobs (
    id TEXT PRIMARY KEY,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    attempt_id TEXT NOT NULL REFERENCES activity_attempts(id) ON DELETE CASCADE,
    artifact_revision_id TEXT NOT NULL,
    kind TEXT NOT NULL,
    rubric_json TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('queued', 'running', 'completed', 'failed', 'needs_review')),
    worker_id TEXT NOT NULL DEFAULT '',
    result_json TEXT NOT NULL DEFAULT 'null',
    error TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    started_at TEXT NOT NULL DEFAULT '',
    completed_at TEXT NOT NULL DEFAULT '',
    attempt_count INTEGER NOT NULL DEFAULT 0,
    available_at TEXT NOT NULL DEFAULT '',
    lease_expires_at TEXT NOT NULL DEFAULT '',
    stage_id TEXT NOT NULL DEFAULT ''
);

CREATE TABLE assessment_calibration_cases (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    activity_id TEXT NOT NULL,
    activity_version TEXT NOT NULL,
    activity_kind TEXT NOT NULL,
    artifact_json TEXT NOT NULL,
    source_packet_id TEXT NOT NULL DEFAULT '',
    rubric_json TEXT NOT NULL,
    expectations_json TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE assessment_calibration_runs (
    id TEXT PRIMARY KEY,
    case_id TEXT NOT NULL REFERENCES assessment_calibration_cases(id) ON DELETE RESTRICT,
    assessor TEXT NOT NULL,
    result_json TEXT NOT NULL,
    mean_absolute_error DOUBLE PRECISION NOT NULL,
    passed INTEGER NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE assessment_adjudications (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL UNIQUE REFERENCES events(id) ON DELETE CASCADE,
    job_id TEXT NOT NULL REFERENCES assessment_jobs(id) ON DELETE RESTRICT,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    adjudicator_id TEXT NOT NULL,
    rationale TEXT NOT NULL,
    original_result_json TEXT NOT NULL DEFAULT 'null',
    final_result_json TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE reading_guides (
    id TEXT NOT NULL,
    version TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    work_id TEXT NOT NULL REFERENCES works(id) ON DELETE RESTRICT,
    edition_id TEXT NOT NULL REFERENCES editions(id) ON DELETE RESTRICT,
    activity_id TEXT NOT NULL,
    activity_version TEXT NOT NULL,
    source_packet_id TEXT NOT NULL REFERENCES source_packets(id) ON DELETE RESTRICT,
    course_id TEXT NOT NULL DEFAULT '',
    release_id TEXT NOT NULL DEFAULT '',
    node_id TEXT NOT NULL DEFAULT '',
    capability_targets_json TEXT NOT NULL DEFAULT '[]',
    prerequisite_capabilities_json TEXT NOT NULL DEFAULT '[]',
    themes_json TEXT NOT NULL DEFAULT '[]',
    difficulty INTEGER NOT NULL CHECK (difficulty BETWEEN 1 AND 5),
    steps_json TEXT NOT NULL,
    rubric_json TEXT NOT NULL,
    created_at TEXT NOT NULL,
    PRIMARY KEY (id, version),
    UNIQUE (activity_id, activity_version)
);

CREATE TABLE reading_annotations (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL UNIQUE REFERENCES events(id) ON DELETE CASCADE,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    attempt_id TEXT NOT NULL REFERENCES activity_attempts(id) ON DELETE CASCADE,
    step_id TEXT NOT NULL,
    edition_id TEXT NOT NULL REFERENCES editions(id) ON DELETE RESTRICT,
    segment_id TEXT NOT NULL REFERENCES segments(id) ON DELETE RESTRICT,
    locator TEXT NOT NULL,
    start_offset INTEGER NOT NULL,
    end_offset INTEGER NOT NULL,
    quote_hash TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('marginalia', 'question', 'claim', 'evidence', 'vocabulary')),
    body TEXT NOT NULL,
    created_at TEXT NOT NULL,
    CHECK (start_offset >= 0 AND end_offset > start_offset)
);

CREATE TABLE learning_studies (
    id TEXT NOT NULL,
    version TEXT NOT NULL,
    title TEXT NOT NULL,
    hypothesis TEXT NOT NULL,
    analysis_plan TEXT NOT NULL,
    primary_metric TEXT NOT NULL CHECK (primary_metric IN ('eligible_evidence_rate', 'delayed_transfer_success_rate', 'eligible_evidence_per_hour')),
    variants_json TEXT NOT NULL,
    control_variant_id TEXT NOT NULL,
    treatment_variant_id TEXT NOT NULL,
    allocation_salt TEXT NOT NULL,
    minimum_sample_size INTEGER NOT NULL CHECK (minimum_sample_size >= 20),
    maximum_sample_size INTEGER NOT NULL,
    noninferiority_margin DOUBLE PRECISION NOT NULL,
    consent_required INTEGER NOT NULL,
    starts_at TEXT NOT NULL,
    ends_at TEXT NOT NULL,
    created_at TEXT NOT NULL,
    PRIMARY KEY (id, version),
    CHECK (maximum_sample_size >= minimum_sample_size)
);

CREATE TABLE study_assignments (
    study_id TEXT NOT NULL,
    study_version TEXT NOT NULL,
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    variant_id TEXT NOT NULL,
    event_id TEXT NOT NULL UNIQUE REFERENCES events(id) ON DELETE CASCADE,
    assigned_at TEXT NOT NULL,
    withdrawn_at TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (study_id, study_version, learner_id)
);

CREATE TABLE generated_items (
    id TEXT PRIMARY KEY,
    course_id TEXT NOT NULL,
    release_id TEXT NOT NULL,
    node_id TEXT NOT NULL,
    knowledge_point_id TEXT NOT NULL,
    capability_id TEXT NOT NULL,
    partition TEXT NOT NULL CHECK (partition IN ('acquisition', 'review')),
    problem_json TEXT NOT NULL,
    content_hash TEXT NOT NULL,
    content_version TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('approved', 'rejected')),
    provenance_json TEXT NOT NULL,
    validation_json TEXT NOT NULL,
    generation_trace_json TEXT NOT NULL,
    review_trace_json TEXT NOT NULL,
    rejection_reasons_json TEXT NOT NULL,
    created_at TEXT NOT NULL,
    approved_at TEXT NOT NULL DEFAULT '',
    UNIQUE (course_id, release_id, knowledge_point_id, content_hash),
    UNIQUE (course_id, release_id, knowledge_point_id, content_version)
);

CREATE TABLE fresh_item_jobs (
    id TEXT PRIMARY KEY,
    course_id TEXT NOT NULL,
    release_id TEXT NOT NULL,
    capability_id TEXT NOT NULL,
    partition TEXT NOT NULL CHECK (partition IN ('acquisition', 'review')),
    requested_count INTEGER NOT NULL CHECK (requested_count BETWEEN 1 AND 20),
    approved_count INTEGER NOT NULL DEFAULT 0,
    model TEXT NOT NULL,
    effort TEXT NOT NULL,
    review_model TEXT NOT NULL,
    review_effort TEXT NOT NULL,
    evaluator_model TEXT NOT NULL,
    evaluator_effort TEXT NOT NULL,
    skill_json TEXT NOT NULL,
    max_rounds INTEGER NOT NULL CHECK (max_rounds BETWEEN 1 AND 10),
    max_attempts INTEGER NOT NULL CHECK (max_attempts BETWEEN 1 AND 10),
    trigger TEXT NOT NULL CHECK (trigger IN ('runtime', 'tutor', 'admin')),
    requested_by TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('queued', 'running', 'completed', 'failed')),
    worker_id TEXT NOT NULL DEFAULT '',
    attempt_count INTEGER NOT NULL DEFAULT 0,
    report_json TEXT NOT NULL DEFAULT 'null',
    error TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    started_at TEXT NOT NULL DEFAULT '',
    completed_at TEXT NOT NULL DEFAULT '',
    available_at TEXT NOT NULL DEFAULT '',
    lease_expires_at TEXT NOT NULL DEFAULT '',
    skill_name TEXT NOT NULL DEFAULT '',
    skill_path TEXT NOT NULL DEFAULT '',
    skill_sha256 TEXT NOT NULL DEFAULT '',
    CHECK (approved_count BETWEEN 0 AND requested_count)
);

CREATE TABLE user_accounts (
    username TEXT PRIMARY KEY,
    learner_id TEXT NOT NULL UNIQUE REFERENCES learners(id) ON DELETE CASCADE,
    password_hash TEXT NOT NULL,
    created_at TEXT NOT NULL,
    password_changed_at TEXT NOT NULL,
    onboarding_required INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE auth_sessions (
    token_sha256 TEXT PRIMARY KEY,
    username TEXT NOT NULL REFERENCES user_accounts(username) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    expires_at TEXT NOT NULL
);

CREATE TABLE learner_course_activity (
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    course_id TEXT NOT NULL,
    first_studied_at TEXT NOT NULL DEFAULT '',
    last_studied_at TEXT NOT NULL DEFAULT '',
    last_action_at TEXT NOT NULL DEFAULT '',
    event_count INTEGER NOT NULL DEFAULT 0,
    sessions INTEGER NOT NULL DEFAULT 0,
    problem_attempts INTEGER NOT NULL DEFAULT 0,
    satisfactory_problems INTEGER NOT NULL DEFAULT 0,
    lesson_completions INTEGER NOT NULL DEFAULT 0,
    lesson_failures INTEGER NOT NULL DEFAULT 0,
    review_completions INTEGER NOT NULL DEFAULT 0,
    review_correct INTEGER NOT NULL DEFAULT 0,
    review_total INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (learner_id, course_id)
);

CREATE TABLE learner_problem_history (
    learner_id TEXT NOT NULL REFERENCES learners(id) ON DELETE CASCADE,
    course_id TEXT NOT NULL,
    release_id TEXT NOT NULL,
    node_id TEXT NOT NULL,
    knowledge_point_id TEXT NOT NULL,
    problem_id TEXT NOT NULL,
    first_attempt_at TEXT NOT NULL,
    first_completed_at TEXT NOT NULL DEFAULT '',
    last_completed_at TEXT NOT NULL DEFAULT '',
    completion_count INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (learner_id, course_id, release_id, node_id, knowledge_point_id, problem_id)
);

CREATE TABLE billing_accounts (
    username TEXT PRIMARY KEY REFERENCES user_accounts(username) ON DELETE CASCADE,
    stripe_customer_id TEXT NOT NULL DEFAULT '',
    stripe_subscription_id TEXT NOT NULL DEFAULT '',
    stripe_price_id TEXT NOT NULL DEFAULT '',
    subscription_status TEXT NOT NULL DEFAULT 'unpaid' CHECK (subscription_status IN ('unpaid', 'incomplete', 'incomplete_expired', 'trialing', 'active', 'past_due', 'canceled', 'paused')),
    current_period_end TEXT NOT NULL DEFAULT '',
    cancel_at_period_end INTEGER NOT NULL DEFAULT 0,
    last_event_created_at TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL
);

CREATE TABLE stripe_webhook_events (
    id TEXT PRIMARY KEY,
    event_type TEXT NOT NULL,
    event_created_at TEXT NOT NULL,
    processed_at TEXT NOT NULL
);

CREATE INDEX learners_tenant_idx ON learners(tenant_id, id);
CREATE INDEX events_learner_time_idx ON events(learner_id, occurred_at, id);
CREATE INDEX events_course_node_time_idx ON events(course_id, node_id, occurred_at);
CREATE INDEX events_operation_idx ON events(operation_id) WHERE operation_id <> '';
CREATE UNIQUE INDEX events_learner_sequence_idx ON events(learner_id, learner_sequence) WHERE learner_id <> '';
CREATE INDEX events_learner_session_sequence_idx ON events(learner_id, session_id, learner_sequence);
CREATE INDEX sessions_learner_course_time_idx ON sessions(learner_id, course_id, started_at);
CREATE INDEX queue_items_node_idx ON queue_items(learner_id, course_id, node_id);
CREATE INDEX problem_attempts_content_idx ON problem_attempts(course_id, problem_id, created_at);
CREATE INDEX problem_attempts_outcome_idx ON problem_attempts(course_id, problem_id, satisfactory, created_at);
CREATE INDEX problem_attempts_version_idx ON problem_attempts(course_id, node_id, knowledge_point_id, problem_id, content_version, created_at);
CREATE INDEX problem_attempts_practice_idx ON problem_attempts(learner_id, course_id, queue_id, node_id, practice_mode, created_at);
CREATE UNIQUE INDEX problem_attempts_operation_idx ON problem_attempts(operation_id) WHERE operation_id <> '';
CREATE INDEX problem_attempts_release_idx ON problem_attempts(learner_id, course_id, release_id, node_id, knowledge_point_id, problem_id, created_at);
CREATE INDEX problem_attempts_learner_created_idx ON problem_attempts(learner_id, created_at);
CREATE INDEX tutor_chats_problem_idx ON tutor_chats(course_id, problem_id, created_at);
CREATE INDEX tutor_chats_node_idx ON tutor_chats(course_id, node_id, created_at);
CREATE INDEX content_reports_problem_idx ON content_reports(course_id, problem_id, status, created_at);
CREATE INDEX content_reports_node_idx ON content_reports(course_id, node_id, status, created_at);
CREATE INDEX content_reports_status_idx ON content_reports(status, created_at);
CREATE INDEX idempotency_updated_idx ON idempotency_records(updated_at);
CREATE INDEX assistance_attempt_idx ON assistance_events(learner_id, course_id, session_id, queue_id, node_id, created_at);
CREATE INDEX capability_observations_capability_idx ON capability_observations(learner_id, course_id, release_id, capability_id, observed_at);
CREATE INDEX capability_observations_activity_idx ON capability_observations(learner_id, course_id, activity_id, observed_at);
CREATE INDEX editions_work_idx ON editions(work_id, created_at);
CREATE INDEX segments_edition_order_idx ON segments(edition_id, ordinal, id);
CREATE INDEX source_packet_order_idx ON source_packet_segments(packet_id, visibility, position);
CREATE INDEX activity_definitions_kind_idx ON activity_definitions(kind, created_at);
CREATE INDEX activity_attempts_learner_idx ON activity_attempts(learner_id, status, started_at);
CREATE INDEX stage_submissions_attempt_idx ON activity_stage_submissions(attempt_id, submitted_at);
CREATE UNIQUE INDEX activity_stage_submissions_stage_idx ON activity_stage_submissions(attempt_id, stage_id);
CREATE INDEX artifacts_learner_idx ON artifacts(learner_id, created_at);
CREATE INDEX artifact_revisions_lineage_idx ON artifact_revisions(artifact_id, created_at);
CREATE UNIQUE INDEX artifact_revisions_parent_idx ON artifact_revisions(artifact_id, parent_revision_id) WHERE parent_revision_id <> '';
CREATE INDEX dialogue_sessions_learner_idx ON dialogue_sessions(learner_id, created_at);
CREATE INDEX dialogue_turns_session_idx ON dialogue_turns(dialogue_id, created_at);
CREATE INDEX assessment_jobs_queue_idx ON assessment_jobs(status, created_at);
CREATE INDEX assessment_jobs_learner_idx ON assessment_jobs(learner_id, created_at);
CREATE INDEX assessment_jobs_claim_idx ON assessment_jobs(status, available_at, lease_expires_at, created_at);
CREATE INDEX assessment_jobs_stage_idx ON assessment_jobs(attempt_id, stage_id, created_at);
CREATE INDEX assessment_calibration_assessor_idx ON assessment_calibration_runs(assessor, created_at);
CREATE INDEX assessment_adjudications_job_idx ON assessment_adjudications(job_id, created_at);
CREATE INDEX reading_guides_work_idx ON reading_guides(work_id, created_at);
CREATE INDEX reading_annotations_attempt_idx ON reading_annotations(learner_id, attempt_id, created_at, id);
CREATE INDEX reading_annotations_segment_idx ON reading_annotations(edition_id, segment_id, created_at);
CREATE INDEX learning_studies_window_idx ON learning_studies(starts_at, ends_at, id, version);
CREATE INDEX study_assignments_learner_idx ON study_assignments(learner_id, assigned_at, study_id);
CREATE INDEX study_assignments_study_idx ON study_assignments(study_id, study_version, variant_id, assigned_at);
CREATE INDEX generated_items_target_idx ON generated_items(course_id, release_id, capability_id, status, created_at);
CREATE UNIQUE INDEX fresh_item_jobs_active_target_idx ON fresh_item_jobs(course_id, release_id, capability_id, partition) WHERE status IN ('queued', 'running');
CREATE INDEX fresh_item_jobs_claim_idx ON fresh_item_jobs(status, available_at, lease_expires_at, created_at);
CREATE INDEX fresh_item_jobs_target_idx ON fresh_item_jobs(course_id, release_id, capability_id, partition, created_at);
CREATE INDEX auth_sessions_expiry_idx ON auth_sessions(expires_at);
CREATE UNIQUE INDEX billing_customer_idx ON billing_accounts(stripe_customer_id) WHERE stripe_customer_id <> '';
CREATE UNIQUE INDEX billing_subscription_idx ON billing_accounts(stripe_subscription_id) WHERE stripe_subscription_id <> '';
CREATE INDEX stripe_webhook_processed_idx ON stripe_webhook_events(processed_at);

CREATE VIEW content_quality_signals AS
    SELECT id, 'tutor_chat' AS kind, learner_id, course_id, session_id, queue_id,
        node_id, knowledge_point_id, problem_id, screen_index, '' AS page_kind,
        learner_message AS message, tutor_message AS response, provider,
        '' AS status, content_version, '' AS resolution, '' AS resolved_at, created_at
    FROM tutor_chats
    UNION ALL
    SELECT id, 'reported_error' AS kind, learner_id, course_id, session_id, queue_id,
        node_id, knowledge_point_id, problem_id, screen_index, page_kind,
        message, '' AS response, '' AS provider, status, content_version,
        resolution, resolved_at, created_at
    FROM content_reports;
