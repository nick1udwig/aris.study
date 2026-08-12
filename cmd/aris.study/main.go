package main

import (
	"fmt"
	"os"
)

const defaultAPI = "http://127.0.0.1:8080"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Print(`usage: aris.study <command>

backend:
  serve                 run backend HTTP server with a Codex or OpenAI LLM backend
  dev-serve             run learner/graph dev UIs and restart on Go/course changes
  codex-smoke           start codex app-server over stdio and initialize it
  runtime-config        show learner frontend runtime flags
  migrate-postgres      atomically copy a legacy SQLite store into empty PostgreSQL

course:
  catalog               show the learner-facing course catalog
  courses               list full debug course graphs
  course <id>           show a full course graph
  media <course> <asset> [--out file|-]
  add-course --file f
  export-course <id> --out f
  validate-course --file f
  validate-catalog --courses dir
  validate-work --file f    validate a Great Works reading bundle offline
  add-work --file f         publish a validated reading bundle (work, packets, guides)
  generate-items --course ID --release ID --capability ID --model MODEL --skill SKILL
  compare-courses baseline.json candidate.json
  tutor-harness --trajectory f --models model-a,model-b --out report.html
  learner-trajectory --file f [--api URL] [--json-out report.json]

learner:
  create-learner <username> <password-or-sha256> [--raw-password]
                        create a learner login (system admin; SHA-256 input by default)
  status <id>           show learner profile
  recent <id> <course>  show most recent queue
  work <id> <course>    progress through the next queue item interactively
  work-one <id> <course> [answer]
  work-one-question <id> <course> <question>
  ask-general <id> --question text
  events [id]           show action log

content operations:
  report-page <id> <course> --node id --kind lesson|example|problem --message text
  content-analytics [--course id] [--min-exposures N]
  content-signals [--kind reported_error] [--status open]
  content-report <id> --status resolved --resolution text

debug/workflow:
  frontier <id> <course>
  reviews <id> <course>
  generate-queue <id> <course> [--seed N] [--max N]
  diagnostic <id> <course> [--max N]
  next <id> <course>
  progress <id> <course> --queue id --node id --screen N
  answer <id> <course> --node id --kp id --problem id --answer text [--duration-ms N]
  debug-skip-problem <id> <course> --queue id --node id --kp id --problem id
  ask <id> <course> --node id --question text [--screen N]
  finish <id> <course> <node> [--type lesson] --correct N --total N [--looked-up]
  debug-node <course> <node>
  debug-review <id> <course> <node>

All endpoint-backed commands accept --api, defaulting to http://127.0.0.1:8080.
`)
}
