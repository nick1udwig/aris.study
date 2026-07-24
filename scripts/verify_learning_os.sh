#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/.." && pwd)"
courses_root="$(cd "${repo_root}/../courses" && pwd)"
attestation_path="${1:-${repo_root}/artifacts/verification-attestation.json}"
trajectory_report_dir="${ARIS_STUDY_TRAJECTORY_REPORT_DIR:-/tmp/aris-study-trajectory-reports}"
task_gocache="${GOCACHE:-/tmp/aris-study-go-cache}"
export GOCACHE="${task_gocache}"

cd "${repo_root}"
if [[ -n "$(git status --porcelain --untracked-files=all)" ]]; then
  echo "verification requires a clean worktree so the attested commit matches the tested files" >&2
  exit 1
fi
mkdir -p "${trajectory_report_dir}" "$(dirname "${attestation_path}")"

go test ./...
go vet ./...
npm run build --workspaces --if-present
python3 -m unittest discover -s "${courses_root}/skills/course-graph-builder/scripts" -p 'test_*.py'
python3 -m unittest discover \
  -s "${courses_root}/skills/convert-course-graphs/scripts" \
  -p 'test_convert_course_graphs.py'
python3 "${courses_root}/skills/convert-course-graphs/scripts/convert_course_graphs.py" \
  --catalog "${courses_root}/course-graphs" --check
python3 scripts/verify_catalog.py

trajectory_count=0
for trajectory in trajectories/learners/*.json; do
  trajectory_count=$((trajectory_count + 1))
  report_name="$(basename "${trajectory}" .json)"
  go run ./cmd/aris.study learner-trajectory \
    --file "${trajectory}" \
    --json-out "${trajectory_report_dir}/${report_name}.json"
done

npm run test:browser --workspace @aris.study/learn
browser_count="$(awk '/^test\(/ { count += 1 } END { print count + 0 }' frontends/learn/tests/*.spec.js)"
commit_sha="$(git rev-parse HEAD)"

printf '%s\n' \
  '{' \
  "  \"commit_sha\": \"${commit_sha}\"," \
  '  "unit_tests_passed": true,' \
  '  "vet_passed": true,' \
  '  "graph_schema_v3_verified": true,' \
  '  "catalog_verified": true,' \
  "  \"trajectory_scenarios\": ${trajectory_count}," \
  "  \"trajectory_passed\": ${trajectory_count}," \
  "  \"browser_scenarios\": ${browser_count}," \
  "  \"browser_passed\": ${browser_count}" \
  '}' > "${attestation_path}"

echo "learning OS verification passed; attestation: ${attestation_path}"
