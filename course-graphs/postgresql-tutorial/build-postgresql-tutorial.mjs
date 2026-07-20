import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const courseID = "postgresql-tutorial";
const graphFile = path.join(here, "postgresql-tutorial-sol-u-v0.json");
const sourceMapFile = path.join(here, "postgresql-tutorial-sol-u-v0.source-map.json");

const lines = (...parts) => parts.join("\n");

function written(suffix, prompt, rubric, sampleAnswer, reservedForReview = false) {
  return {
    suffix,
    type: "written",
    prompt,
    rubric,
    sample_answer: sampleAnswer,
    reserved_for_review: reservedForReview,
  };
}

function multipleChoice(suffix, prompt, choiceTexts, correctIndex, rubric, reservedForReview = false) {
  const ids = ["A", "B", "C", "D", "E", "F"];
  return {
    suffix,
    type: "multiple_choice",
    prompt,
    choices: choiceTexts.map((text, index) => ({ id: ids[index], text })),
    correct_answer: ids[correctIndex],
    rubric,
    reserved_for_review: reservedForReview,
  };
}

function lesson({
  id,
  title,
  summary,
  kpTitle,
  exposition,
  examples,
  problems,
  keyPrerequisites = [],
  tags = [],
  sources,
  representation,
  terms = [],
}) {
  const kpID = `${id}-core`;
  return {
    graph: {
      id,
      title,
      summary,
      knowledge_points: [
        {
          id: kpID,
          title: kpTitle,
          exposition,
          example: examples[0],
          examples,
          problems: problems.map(({ suffix, ...problem }) => ({ id: `${kpID}-${suffix}`, ...problem })),
          key_prerequisites: keyPrerequisites,
        },
      ],
      tags,
    },
    sources: sources.map((entry) => ({
      disposition: "teach",
      source_role: "direct",
      ...entry,
      node_id: id,
      knowledge_point_id: kpID,
    })),
    representation: {
      knowledge_point_id: kpID,
      ...representation,
    },
    terms: terms.map((entry) => ({ knowledge_point_id: kpID, ...entry })),
  };
}

const lessons = [
  lesson({
    id: "postgresql-tutorial-destination",
    title: "From Stored Rows to Reliable Answers",
    summary: "Judge whether a proposed table result answers a concrete data question without losing or inventing records.",
    kpTitle: "A database answer must match the requested result",
    exposition: lines(
      "A useful database starts with ordinary records—orders, books, measurements, or accounts—and turns a precise question into a checkable result. This course leads to a small PostgreSQL database that you can create, query, combine, summarize, change, and protect.",
      "",
      "For now, focus on one relationship: the answer must contain exactly the records and details the question asks for. You do **not** need SQL spelling, server setup, or advanced terminology yet. Later lessons unpack those mechanisms.",
      "",
      "A typical journey is: store well-shaped records, state the requested subset or calculation, then verify that the returned table still answers the original question."
    ),
    examples: [
      lines(
        "A community shelf records these books:",
        "",
        "| title | available | shelf |",
        "| --- | ---: | --- |",
        "| *River Map* | 2 | A |",
        "| *Night Code* | 0 | B |",
        "| *Seed Atlas* | 1 | A |",
        "",
        "The question is, ‘Which titles on shelf A can be borrowed now?’ Keeping the two shelf-A rows and then excluding the row with zero copies yields *River Map* and *Seed Atlas*. The result preserves the requested title field and omits the unavailable book."
      ),
      lines(
        "A repairs table contains `(ticket 31, open)`, `(ticket 32, closed)`, and `(ticket 33, open)`. The question asks for the **number** of open tickets, not their identifiers. Selecting the two open records and reporting the count gives `2`; returning `31, 33` would identify the right records but use the wrong result shape."
      ),
    ],
    problems: [
      multipleChoice(
        "match-result",
        "A table lists `(Mina, west, paid)`, `(Omar, east, paid)`, and `(Tess, west, unpaid)`. Which result exactly answers ‘Which paid customers are in the west region?’",
        ["Mina", "Mina and Tess", "Mina and Omar", "Tess"],
        0,
        "Only Mina satisfies both supplied conditions: west region and paid status."
      ),
      written(
        "construct-result",
        "A sensor table contains `(S1, 18°C)`, `(S2, 24°C)`, `(S3, 21°C)`, and `(S4, 27°C)`. Write the sensor IDs that answer ‘Which sensors read above 22°C?’ and explain why each omitted row is excluded.",
        "The answer must give S2 and S4, apply the strict ‘above 22°C’ boundary, and explain that S1 and S3 are at or below 22°C. Equivalent ordering is acceptable.",
        "S2 and S4. Their readings are 24°C and 27°C. S1 and S3 are omitted because 18°C and 21°C are not above 22°C."
      ),
      multipleChoice(
        "shape-transfer",
        "An inventory has four rows with category `cable`: quantities 3, 5, 0, and 2. The question asks ‘How many cable units are in stock in total?’ Which answer has the requested meaning?",
        ["4", "3, 5, 0, 2", "10", "cable"],
        2,
        "The requested result is a total quantity, so the four supplied quantities must be added to obtain 10."
      ),
      written(
        "diagnose-extra-row",
        "A roster contains `(Ari, choir)`, `(Bo, chess)`, `(Cy, choir)`, and `(Dee, robotics)`. A proposed answer to ‘List choir members’ is `Ari, Bo, Cy`. Diagnose the extra record and provide the corrected result.",
        "The response must identify Bo as the unsupported record because Bo's activity is chess and give Ari and Cy as the complete corrected result.",
        "Bo is extra because the supplied row places Bo in chess, not choir. The corrected result is Ari and Cy."
      ),
      written(
        "review-boundary",
        "A delivery table contains `(D1, 5 kg)`, `(D2, 7 kg)`, `(D3, 7 kg)`, and `(D4, 9 kg)`. During delayed review, answer ‘Which deliveries weigh less than 7 kg?’ and justify the boundary treatment.",
        "The answer must include D1 only and explicitly exclude D2 and D3 because ‘less than’ does not include equality. D4 is also excluded as greater than 7 kg.",
        "D1 only. Its 5 kg weight is below 7 kg; the two 7 kg deliveries are equal to the boundary, and D4 is above it.",
        true
      ),
      multipleChoice(
        "review-result-kind",
        "A log has five successful requests and two failed requests. During delayed review, which result answers ‘What fraction of the seven requests failed?’",
        ["2", "5/7", "2/7", "failed"],
        2,
        "Two of the seven supplied requests failed, so the requested fraction is 2/7 rather than a count or success fraction.",
        true
      ),
    ],
    tags: ["course-orientation", "postgresql", "data-questions"],
    sources: [
      {
        source_anchor: "course-sources/tutorial.md:1-7; PostgreSQL 18 tutorial overview",
        source_atom: "The tutorial promises hands-on introductory experience with PostgreSQL, relational database concepts, and SQL without claiming comprehensive coverage.",
        learner_action: "Verify that a concrete table result preserves the records and output shape requested by a motivating data question.",
        source_role: "synthesis",
      },
    ],
    representation: {
      source_anchor: "course-sources/tutorial.md:5-7",
      relationship: "Raw records are narrowed or summarized into a result that must still match the original question.",
      meaningful_visual: true,
      representation: "postgresql-course-destination-map attached to the first worked example",
      learner_action: "Trace a small question from source rows through selection to its answer table.",
      text_alternative: "The worked example supplies the same source rows, question, filtering decision, and result as a Markdown table and prose trace.",
    },
    terms: [
      {
        term: "record",
        first_learner_visible_use: "orientation exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The exposition immediately instantiates records as orders, books, measurements, or accounts; the worked table shows one record per row.",
      },
    ],
  }),

  lesson({
    id: "postgresql-client-server-session",
    title: "PostgreSQL Client–Server Sessions",
    summary: "Trace a database request to the process and machine responsible for each action or file.",
    kpTitle: "The client requests database work that the server performs",
    exposition: lines(
      "PostgreSQL uses a **client/server model**. A client is the program a person or application uses to request database work. The server program, called `postgres`, manages database files, accepts connections, and performs the requested actions.",
      "",
      "The client and server may run on one host or on different hosts connected by TCP/IP. Their roles stay distinct even when both programs share one machine. One PostgreSQL server can accept concurrent clients; it starts a separate server process for each connection while the original server process keeps listening for new connections."
    ),
    examples: [
      lines(
        "Nia runs a desktop client on `laptop-a` and connects to PostgreSQL on `db-host`. Her client sends a query over the network; a server-side process executes it against database files on `db-host` and sends rows back. The requesting program remains the client even though the server does the database work."
      ),
      lines(
        "A web server and a text terminal connect at the same time. The listening `postgres` process accepts both connections and creates one server process for each. Closing the terminal ends its associated process without requiring the web application's session to end."
      ),
    ],
    problems: [
      multipleChoice(
        "assign-request-role",
        "A reporting app on `analyst-pc` sends a query to PostgreSQL on `data-box`. Which component is the client in this interaction?",
        ["The reporting app on `analyst-pc`", "The database files on `data-box`", "The connection's server process", "The returned result rows"],
        0,
        "The reporting app initiates the database request, so it occupies the client role."
      ),
      written(
        "trace-query",
        "A phone app connects to a PostgreSQL server on another machine and requests the row for order 88. Trace the request through the client, network, server process, database files, and returned result.",
        "The trace must assign request construction/display to the phone client, transport to the network, file access and query execution to the server-side process, and the returned row to the server-to-client response. Equivalent wording is acceptable.",
        "The phone app sends the order-88 request across the network. The connection's server process reads or computes from database files on the server machine, then sends the resulting row back for the phone app to display."
      ),
      multipleChoice(
        "concurrency",
        "Three clients are connected. Client B disconnects while clients A and C keep working. Which process behavior matches the tutorial architecture?",
        ["The listening server and all connection processes stop", "Only B's associated server process can end; the listener still accepts connections", "Client A inherits B's database files", "The server moves B's process onto client C"],
        1,
        "Per-connection server processes come and go independently while the original listener remains available."
      ),
      written(
        "same-host-roles",
        "A command-line client and the PostgreSQL server both run on `lab-one`. Explain why sharing a host does not make them one program, assigning request construction, database-file management, and result display to the correct role.",
        "The answer must keep the programs distinct: the client constructs the request and displays the result, while the server manages database files and performs the requested database action. It must not use host location as the role definition.",
        "Even on lab-one, the command-line client constructs the request and displays returned rows. The PostgreSQL server is a separate program that manages the database files and performs the database action."
      ),
      multipleChoice(
        "review-role",
        "During delayed review, a dashboard sends `SELECT total FROM invoices` and receives `420`. Which component normally manages the database files used to produce `420`?",
        ["The dashboard's display widget", "The TCP/IP cable", "The PostgreSQL server process", "The user's keyboard driver"],
        2,
        "The PostgreSQL server manages the database files and performs the action requested by the client dashboard.",
        true
      ),
      written(
        "review-listener",
        "During delayed review, a database host has one listening PostgreSQL process and four active client connections. One new client connects and one old client disconnects. Describe the continuing role of the listener and the change in associated connection processes.",
        "The response must keep the listener running, add a per-connection process for the new client, and allow the disconnected client's associated process to end. It must not claim that every connection shares one transient process.",
        "The listener remains running and accepts the new connection. A new associated server process serves that connection, while the process that served the disconnected client can exit; the other four active sessions are unaffected.",
        true
      ),
    ],
    keyPrerequisites: [],
    tags: ["postgresql", "architecture", "client-server"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §1.2 Architectural Fundamentals, paragraphs 2-4",
        source_atom: "A PostgreSQL session pairs a diverse client application with a server process that manages files, accepts connections, and performs database actions.",
        learner_action: "Assign each step of a concrete database request to the client, network, listening server, connection process, or server-side files.",
      },
      {
        source_anchor: "PostgreSQL 18 §1.2 Architectural Fundamentals, paragraphs 4-5",
        source_atom: "Clients and servers can occupy the same or different hosts, and PostgreSQL handles concurrent clients with a separate process per connection while the original server keeps listening.",
        learner_action: "Assign roles independently of host location and predict process lifetime when clients connect or disconnect.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §1.2 Architectural Fundamentals",
      relationship: "A request and response cross the client/server boundary while database files and connection processes remain server-side.",
      meaningful_visual: true,
      representation: "postgresql-client-server-map attached to the first worked example",
      learner_action: "Trace the request arrows and assign each program, process, file, and result to its role.",
      text_alternative: "The worked trace names both hosts, the network request, the per-connection process, server files, and the returned rows.",
    },
    terms: [
      {
        term: "client/server model",
        first_learner_visible_use: "client–server exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The next two sentences define a client as the requesting program and the server as the program that manages files and performs requests.",
      },
      {
        term: "host",
        first_learner_visible_use: "client–server exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence contrasts one host with different hosts, and the examples instantiate hosts as named machines.",
      },
    ],
  }),

  lesson({
    id: "postgresql-storage-hierarchy",
    title: "The PostgreSQL Storage Hierarchy",
    summary: "Place a column, row, table, database, and database cluster at the correct containment level.",
    kpTitle: "A server instance manages a cluster of databases that contain tables",
    exposition: lines(
      "PostgreSQL organizes stored data in nested levels:",
      "",
      "1. A **column** is a named field with one data type.",
      "2. A **row** supplies one value for each column of its table.",
      "3. A **table** is a named collection of rows with the same named columns.",
      "4. A **database** groups tables.",
      "5. A **database cluster** is the collection of databases managed by one PostgreSQL server instance.",
      "",
      "Here, *cluster* does not mean several networked machines. It names the databases under one server instance."
    ),
    examples: [
      lines(
        "Server instance `lab-postgres` manages the cluster containing databases `courses` and `billing`. In `courses`, table `enrollments` has columns `student_id` and `course_id`; row `(17, 'BIO')` supplies the two values. The hierarchy is `lab-postgres → courses → enrollments → row → column values`."
      ),
      lines(
        "The table `receipts` and table `vendors` can share database `accounts` while database `analytics` remains a separate member of the same cluster. A query connected to `accounts` does not treat `analytics` as another table in `accounts`."
      ),
    ],
    problems: [
      multipleChoice(
        "locate-table",
        "One PostgreSQL server instance manages databases `clinic` and `archive`. Table `visits` is inside `clinic`. Which statement places `visits` correctly?",
        ["`visits` is a database cluster containing `clinic`", "`visits` is a table in the `clinic` database", "`visits` is a column shared by both databases", "`visits` is the server process"],
        1,
        "The supplied containment says that `visits` is a table grouped inside database `clinic`."
      ),
      written(
        "build-hierarchy",
        "A server instance named `pg-main` manages database `museum`; `museum` contains table `artifacts`; `artifacts` has column `catalog_no` and a row whose value is `A-19`. Write the hierarchy from largest managed collection to the value.",
        "The hierarchy must order server/cluster, database, table, row, column, and value without reversing containment. Accept `pg-main cluster` or `cluster managed by pg-main` for the first level.",
        "cluster managed by pg-main → museum database → artifacts table → the supplied row → catalog_no column → A-19 value"
      ),
      multipleChoice(
        "cluster-meaning",
        "A tutorial note says one PostgreSQL server instance constitutes a database cluster containing `alpha` and `beta`. What does `cluster` mean in that sentence?",
        ["The rows of one table", "The client programs on a network", "The collection of databases managed by that server instance", "A mandatory group of physical servers"],
        2,
        "In PostgreSQL's terminology here, the cluster is the collection of databases managed by one server instance."
      ),
      written(
        "diagnose-level",
        "A schema sketch labels `email text` as a row and `(42, 'kai@example.test')` as a column. Diagnose both swapped labels for a table with columns `user_id int` and `email text`.",
        "The response must identify `email text` as a column definition and the two-value tuple as a row whose values align with the two columns.",
        "`email text` defines the named email column and its type. `(42, 'kai@example.test')` is a row: 42 belongs to user_id and the address belongs to email."
      ),
      written(
        "review-separate-databases",
        "During delayed review, server `pg-one` manages databases `sales` and `support`. Both contain a table named `tickets`. Explain why the two `tickets` tables are not one shared table merely because the names match.",
        "The answer must use database containment: each table belongs to a different database in the cluster, so matching local names do not merge their rows.",
        "One `tickets` table is contained by `sales` and the other by `support`. The databases are separate containers, so the matching table names do not make a single shared table.",
        true
      ),
      multipleChoice(
        "review-row-shape",
        "During delayed review, table `points` has columns `x int`, `y int`, and `label text`. Which item is one structurally complete row?",
        ["`x int`", "database `geometry`", "`(3, 8, 'north')`", "cluster `pg-geo`"],
        2,
        "The tuple supplies one value for each of the table's three named columns and is therefore a row.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-client-server-session"],
    tags: ["postgresql", "relational-model", "hierarchy"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.2 Concepts, paragraphs 1-3",
        source_atom: "A relational database stores named tables whose rows share named typed columns; databases group tables, and one server instance's databases form a database cluster.",
        learner_action: "Place supplied values and containers at the correct level of the PostgreSQL storage hierarchy.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.2 Concepts",
      relationship: "Columns and rows nest within tables, tables within databases, and databases within one server-managed cluster.",
      meaningful_visual: true,
      representation: "postgresql-storage-hierarchy-map attached to the first worked example",
      learner_action: "Follow the containment arrows from server instance to a specific cell value.",
      text_alternative: "The exposition gives the same hierarchy as a numbered list and the worked example states every containment step.",
    },
    terms: [
      {
        term: "database cluster",
        first_learner_visible_use: "storage-hierarchy exposition, item 5",
        classification: "defined-locally",
        definition_or_prerequisite: "Item 5 defines it as the databases managed by one PostgreSQL server instance and the next sentence rejects the network-machine interpretation.",
      },
      {
        term: "data type",
        first_learner_visible_use: "storage-hierarchy exposition, item 1",
        classification: "defined-locally",
        definition_or_prerequisite: "It is introduced as the kind of values a named column accepts; concrete `int` and `text` instances appear in problems.",
      },
    ],
  }),

  lesson({
    id: "postgresql-connection-diagnosis",
    title: "Connection-Failure Diagnosis",
    summary: "Use the first concrete error message to distinguish missing tools, unreachable servers, unknown roles, and insufficient privileges.",
    kpTitle: "Connection evidence identifies which prerequisite for access failed",
    exposition: lines(
      "Before a PostgreSQL client can work, the client program must exist, it must reach a running server at the expected host and port, it must name a valid PostgreSQL role, and that role must have permission for the requested action.",
      "",
      "Use the earliest diagnostic evidence:",
      "",
      "| Evidence | Investigate first |",
      "| --- | --- |",
      "| `command not found` | installation or the shell search path |",
      "| no server at the expected socket/host | server state, `PGHOST`, or `PGPORT` |",
      "| `role ... does not exist` | PostgreSQL user name, `-U`, or `PGUSER` |",
      "| `permission denied to create database` | that role's database-creation privilege |",
      "",
      "PostgreSQL roles are distinct from operating-system accounts even when a client defaults to the same name. Do not treat every failure as a password or network problem."
    ),
    examples: [
      lines(
        "`createdb: command not found` appears before any server message. The shell could not locate the client executable, so changing a database role cannot fix this first failure. Installation or the executable search path must be checked first."
      ),
      lines(
        "A client reports `FATAL: role \"nora\" does not exist`. The server was reached far enough to reject a PostgreSQL role. If Nora was assigned role `nora_app`, using `-U nora_app` or `PGUSER=nora_app` addresses the mismatch; changing `PGPORT` is not supported by this evidence."
      ),
    ],
    problems: [
      multipleChoice(
        "missing-command",
        "Running `createdb lab` produces `createdb: command not found` with no PostgreSQL server response. Which check should come first?",
        ["Whether the new database has tables", "Whether the client executable is installed and on the shell search path", "Whether role `lab` has SELECT privilege", "Whether a transaction was committed"],
        1,
        "The shell failed to locate `createdb`, so executable installation or search-path visibility precedes any server-side check."
      ),
      written(
        "remote-endpoint",
        "A client is intended to reach PostgreSQL on host `db.internal` port `5544`, but it tries the local default socket and reports that no server is listening there. State the two connection settings to inspect and why.",
        "The answer must identify `PGHOST` (or an equivalent host option) for `db.internal` and `PGPORT` (or equivalent port option) for 5544, tying both to the observed wrong endpoint.",
        "Inspect PGHOST because the client should contact db.internal rather than a local socket, and inspect PGPORT because the intended server listens on 5544 rather than the default port."
      ),
      multipleChoice(
        "role-mismatch",
        "The server responds `FATAL: role \"sam\" does not exist`, and the administrator says the assigned PostgreSQL role is `sam_reader`. Which change directly addresses the evidence?",
        ["Use `-U sam_reader` or set `PGUSER=sam_reader`", "Rename the operating-system account to `postgres`", "Run `DROP DATABASE sam`", "Add `ORDER BY sam_reader`"],
        0,
        "The server rejected the default role name, so explicitly selecting the assigned PostgreSQL role addresses the mismatch."
      ),
      written(
        "privilege-boundary",
        "A user can connect and run a simple query, but `createdb projectx` returns `permission denied to create database`. Diagnose what has already succeeded and what capability is missing.",
        "The response must say that tool discovery, endpoint reachability, and role existence have succeeded far enough to connect, while the role lacks database-creation authorization. It must not diagnose a missing server.",
        "The client reached the server and authenticated a real role, as shown by the working query. That role lacks the privilege to create a database, so an administrator must grant it or create the database."
      ),
      written(
        "review-evidence-order",
        "During delayed review, a shell first prints `/opt/pgsql/bin/psql: No such file or directory`. A teammate proposes changing `PGHOST`. Explain why that proposal is premature and name the first boundary to repair.",
        "The answer must recognize that the local executable path failed before a network attempt; it should prioritize a valid installation/path and may note that host settings matter only after the client starts.",
        "The shell could not start psql at all, so no host was contacted. Repair the client installation or executable path first; PGHOST can be evaluated after psql runs.",
        true
      ),
      multipleChoice(
        "review-server-state",
        "During delayed review, `psql` exists and attempts the intended host, but the response says the server is not accepting connections on the supplied socket. Which boundary is now implicated most directly?",
        ["Result-row ordering", "Table column types", "Server availability or listening configuration", "Aggregate grouping"],
        2,
        "The client executable ran and attempted a server endpoint; the failure evidence points to server state or listening configuration.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-client-server-session"],
    tags: ["postgresql", "setup", "diagnosis"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §1.1 Installation, paragraphs 1-5",
        source_atom: "PostgreSQL may already be provided, a self-install need not require root access, and nondefault remote setups can require `PGHOST` or `PGPORT`.",
        learner_action: "Determine whether an access failure originates before client startup or at the configured server endpoint.",
      },
      {
        source_anchor: "PostgreSQL 18 §1.3 Creating a Database, diagnostic examples and footnote 1",
        source_atom: "Creation failures distinguish a missing executable, an unavailable server, an unknown PostgreSQL role, and a role without database-creation permission; PostgreSQL role names are distinct from operating-system account names.",
        learner_action: "Classify a fresh diagnostic and select the first supported corrective boundary.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §§1.1, 1.3 diagnostics",
      relationship: "Each error is evidence that execution reached one boundary and failed before the next.",
      meaningful_visual: false,
      representation: "A Markdown evidence-to-boundary table followed by literal diagnostic code",
      learner_action: "Match each supplied diagnostic to the earliest failed boundary.",
      reason: "The exact error strings and their one-to-one diagnostic mappings are faster to compare in a searchable table than in a branched diagram.",
      text_alternative: "The table is already the primary accessible representation.",
    },
    terms: [
      {
        term: "PostgreSQL role",
        first_learner_visible_use: "connection-diagnosis exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The final paragraph states that roles are PostgreSQL identities distinct from operating-system accounts; the table shows role-specific failures.",
      },
      {
        term: "shell search path",
        first_learner_visible_use: "connection-diagnosis evidence table",
        classification: "supplied-for-this-task",
        definition_or_prerequisite: "The first worked example explains it operationally as where the shell looks for the client executable; learners are not assessed on shell configuration syntax.",
      },
    ],
  }),

  lesson({
    id: "postgresql-database-creation",
    title: "Safe Database Creation",
    summary: "Resolve a `createdb` request to a valid name and recognize the authorization boundary.",
    kpTitle: "A database-creation request must resolve to a valid authorized target",
    exposition: lines(
      "A running PostgreSQL server can manage many databases, commonly one per project or user. From a command shell, `createdb mydb` requests a database named `mydb`; success can be silent. `createdb` with no name defaults to the current user name.",
      "",
      "Database names must begin with an alphabetic character and are limited to 63 bytes. Creating a database also requires an authorized PostgreSQL role. A valid name does not substitute for permission, and permission does not repair an invalid target name."
    ),
    examples: [
      lines(
        "Role `mira` is authorized to create databases. Running `createdb` without an argument requests database `mira`; running `createdb garden` requests `garden`. If `garden` succeeds with no printed output, silence is not evidence of failure."
      ),
      lines(
        "Role `devon` proposes database `7notes`. Even if devon has creation permission, the name fails the tutorial's alphabetic-first rule. Conversely, a valid name such as `notes7` still fails if devon lacks database-creation permission."
      ),
    ],
    problems: [
      multipleChoice(
        "creation-default",
        "PostgreSQL role `leo` runs `createdb` with no database argument. Assuming permission and the documented default, which database name is requested?",
        ["postgres", "leo", "createdb", "mydb"],
        1,
        "The no-argument creation default uses the current user/role name, supplied here as `leo`."
      ),
      written(
        "explicit-create",
        "Write the shell command that requests a new database named `field_notes`. Then state what a silent successful return means.",
        "The response must give `createdb field_notes` and explain that no output can indicate success. Equivalent shell-prompt decoration is acceptable.",
        "`createdb field_notes`. If it returns without a message, the creation request succeeded under the tutorial's described behavior."
      ),
      multipleChoice(
        "name-boundary",
        "Which proposed database name satisfies the tutorial's stated first-character rule?",
        ["7archive", "_archive", "archive7", "-archive"],
        2,
        "`archive7` begins with an alphabetic character; the other supplied names do not."
      ),
      multipleChoice(
        "name-byte-limit",
        "A proposed database name begins with a letter but contains 64 single-byte ASCII letters in total. How does it compare with the tutorial's stated naming limit?",
        ["It is one byte over the 63-byte limit", "It is valid because only the first byte counts", "It is valid up to 64 bytes", "It fails only if it contains a digit"],
        0,
        "For single-byte ASCII letters, 64 characters occupy 64 bytes, which exceeds the stated 63-byte database-name limit by one."
      ),
      written(
        "review-authorization",
        "During delayed review, `createdb sketches` reaches the server but returns `permission denied to create database`. Explain whether changing the proposed database name alone resolves the demonstrated problem.",
        "The answer must say no: the demonstrated boundary is the role's creation privilege. A different valid name does not grant authorization; an administrator or authorized role is needed.",
        "No. The server rejected the role's authorization to create databases, not the spelling of sketches. The role needs the creation privilege or an administrator must create the database.",
        true
      ),
      multipleChoice(
        "review-default-versus-explicit",
        "During delayed review, role `tariq` needs database `labwork`, not the default database named after the role. Which request expresses that target directly?",
        ["`createdb`", "`createdb labwork`", "`psql tariq`", "`dropdb labwork`"],
        1,
        "Supplying `labwork` overrides the omitted-name default and directly requests the intended database.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-connection-diagnosis"],
    tags: ["postgresql", "setup", "database-creation"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §1.3 Creating a Database, paragraphs 1-3 and 9-11",
        source_atom: "`createdb name` creates a database, silent return can mean success, an omitted name defaults to the current user name, and names start alphabetically with a 63-byte limit.",
        learner_action: "Construct a creation command and predict its requested database name under explicit or default input.",
      },
      {
        source_anchor: "PostgreSQL 18 §1.3 Creating a Database, permission diagnostic",
        source_atom: "Database creation requires a PostgreSQL role with database-creation authorization.",
        learner_action: "Distinguish an authorization failure from a naming or connectivity failure in a fresh case.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §1.3 Creating a Database",
      relationship: "A creation request resolves an omitted or explicit argument to one database name before the server applies name and authorization checks.",
      meaningful_visual: false,
      representation: "Literal shell commands paired with a compact request-to-target checklist",
      learner_action: "Resolve each supplied `createdb` form to its target and audit the stated name and role evidence.",
      reason: "Exact command arguments and diagnostic strings carry the assessed distinctions more precisely than spatial placement.",
      text_alternative: "The commands, defaults, constraints, and authorization boundary are fully stated in text.",
    },
    terms: [
      {
        term: "database",
        first_learner_visible_use: "database-creation exposition, sentence 1",
        classification: "covered-by-prerequisite",
        definition_or_prerequisite: "postgresql-storage-hierarchy-core defines a database as the container that groups tables.",
      },
    ],
  }),

  lesson({
    id: "postgresql-database-removal",
    title: "Explicit Database Removal",
    summary: "Use `dropdb` only when the named database is the intended irreversible removal boundary.",
    kpTitle: "Database removal requires an explicit irreversible target",
    exposition: lines(
      "The shell command `dropdb mydb` physically removes the named database's files and cannot be undone. Unlike `createdb`, `dropdb` does not default the database name: the command must identify its target explicitly.",
      "",
      "The target is the whole database, not one table or selected rows. Verify the target, ownership, and intent before running the command. PostgreSQL permits removal only by the database owner or a superuser, and a connected session cannot remove its own current database."
    ),
    examples: [
      lines(
        "A project database `sandbox` is no longer needed, and its owner has verified the target. `dropdb sandbox` requests removal of the whole database. If only table `scratch_rows` should disappear, this command crosses the requested boundary by destroying every table in `sandbox`."
      ),
      lines(
        "A session is connected to database `practice` and tries to remove `practice`. The target name is explicit, but the current connection is another safety boundary: switch to a different database before an authorized owner removes practice."
      ),
    ],
    problems: [
      multipleChoice(
        "explicit-removal-target",
        "Which command explicitly requests irreversible removal of database `demo_lab`?",
        ["`dropdb demo_lab`", "`dropdb`", "`createdb demo_lab`", "`DELETE FROM demo_lab`"],
        0,
        "Database removal uses `dropdb` with the target name; no database-name default supplies the target."
      ),
      written(
        "prevent-wrong-drop",
        "A teammate wants to delete one staging table but proposes `dropdb reports`. Diagnose the object-boundary error and state the irreversible effect if the command succeeds.",
        "The answer must distinguish a database from one table and state that `dropdb reports` removes the entire `reports` database and its files without an undo path.",
        "`dropdb` targets the database, not a table. If it succeeds, every object and the associated files in reports are physically removed, so it is not a one-table cleanup."
      ),
      multipleChoice(
        "no-removal-default",
        "Role `uma` runs `dropdb` without naming a database. Which tutorial rule determines the outcome before any target can be removed?",
        ["The role-name default removes database uma", "The command needs an explicit database name", "Every database in the cluster is removed", "PostgreSQL chooses the newest database"],
        1,
        "Removal has no role-name target default, so an omitted database argument does not identify an object to remove."
      ),
      written(
        "current-connection-boundary",
        "Owner `kai` is connected to database `archive` and wants to remove `archive`. State the additional step implied by the tutorial before issuing the explicit removal request, then give that request.",
        "The answer must say to connect to a different database first and then give `dropdb archive`; it should preserve the ownership and intent assumptions supplied by the case.",
        "Kai must leave archive by connecting to a different database. From there, the explicit request is `dropdb archive`."
      ),
      written(
        "review-irreversibility",
        "During delayed review, an owner has two similarly named databases, `project_live` and `project_old`. Explain why `dropdb project_old` requires target verification even though the command is syntactically complete.",
        "The answer must connect explicit target verification to irreversible whole-database file removal and distinguish syntactic completeness from correct intent.",
        "The command names a valid-looking target, but success irreversibly removes the whole named database. The owner must verify that project_old—not project_live—is the intended object before running it.",
        true
      ),
      multipleChoice(
        "review-owner-boundary",
        "During delayed review, a connected role names database `retired` correctly but neither owns it nor has superuser authority. Which boundary prevents removal?",
        ["Column ordering", "Database-removal authorization", "SELECT-list shape", "Aggregate grouping"],
        1,
        "A correct target name does not grant removal authority; the database owner or a superuser must perform the operation.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-database-creation"],
    tags: ["postgresql", "setup", "database-removal", "safety"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §1.3 Creating a Database, final paragraphs",
        source_atom: "`dropdb name` requires an explicit database name and irreversibly removes that database's files; only its owner or a superuser may remove it, and a session cannot remove the database to which it is connected.",
        learner_action: "Reject a removal request whose target, authorization, connection state, or reversibility does not match a fresh case.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §1.3 Creating a Database, final paragraphs",
      relationship: "One explicit shell argument identifies the whole irreversible database target, subject to ownership and current-connection guards.",
      meaningful_visual: false,
      representation: "Literal `dropdb` commands with an object-boundary and authorization checklist",
      learner_action: "Audit each removal request against its named database, intended object scope, role authority, and current connection.",
      reason: "The precise target string and stated guards are compact symbolic checks; a diagram would add decoration without a new spatial relationship.",
      text_alternative: "Every guard and effect is stated in selectable text.",
    },
    terms: [],
  }),

  lesson({
    id: "postgresql-command-surfaces",
    title: "PostgreSQL Command Surfaces",
    summary: "Decide whether an instruction belongs to the operating-system shell, psql itself, or the SQL sent to the server.",
    kpTitle: "Each command form belongs to one interpreter",
    exposition: lines(
      "The tutorial crosses three command surfaces:",
      "",
      "| Surface | Recognizable form | Example |",
      "| --- | --- | --- |",
      "| operating-system shell | launches a program | `psql mydb` |",
      "| `psql` meta-command | begins with a backslash | `\\h`, `\\?`, `\\i file.sql`, `\\q` |",
      "| SQL statement | sent to PostgreSQL; normally ends with `;` | `SELECT 2 + 2;` |",
      "",
      "`psql` accepts multiline SQL until the semicolon. SQL whitespace can separate tokens freely; `--` starts a comment through the line end. Unquoted SQL keywords and identifiers are case-insensitive, while double-quoted identifiers preserve case.",
      "",
      "Within `psql`, `\\h` shows SQL syntax help, `\\?` shows meta-command help, `\\i basics.sql` reads commands from a file, and `\\q` exits. Starting `psql -s mydb` requests single-step mode, pausing before each statement is sent."
    ),
    examples: [
      lines(
        "At a shell, `psql mydb` launches the client. At the resulting `mydb=>` prompt, the two-line input `SELECT 3 +\n4;` is one SQL statement because the semicolon ends it. Typing `\\q` is not SQL; `psql` handles the backslash command and returns to the shell."
      ),
      lines(
        "Inside `psql`, `\\i setup.sql` asks the client to read a file of commands. By contrast, `SELECT current_date; -- show today` is SQL sent to the server, and the text after `--` is ignored through that line's end."
      ),
    ],
    problems: [
      multipleChoice(
        "classify-help",
        "At a `psql` prompt, which input asks `psql` for SQL-command syntax help rather than sending SQL to the server?",
        ["`SELECT help;`", "`psql --help`", "`\\h`", "`HELP;`"],
        2,
        "A leading backslash marks `\\h` as a `psql` meta-command, and the tutorial assigns it SQL syntax help."
      ),
      written(
        "complete-multiline",
        "A learner has typed `SELECT 8 +` and then a newline followed by `5` at a `psql` prompt. State the character needed to terminate and send this SQL statement, then give the complete two-line input.",
        "The answer must identify the semicolon and show it after 5. Whitespace/newline layout may vary because SQL accepts free whitespace between these tokens.",
        "Add `;` after 5:\n```sql\nSELECT 8 +\n5;\n```"
      ),
      multipleChoice(
        "comment-boundary",
        "What SQL does PostgreSQL receive from the line `SELECT 9; -- temporary check`?",
        ["`SELECT 9;`", "`temporary check`", "`SELECT 9; temporary check`", "No statement because comments cancel the whole line"],
        0,
        "The two dashes start a comment at that point, leaving the preceding `SELECT 9;` statement intact."
      ),
      written(
        "script-mode",
        "You are at the operating-system shell and want to open database `practice` in psql single-step mode, then inside psql read `lesson.sql`. Write the two commands at their correct surfaces.",
        "The answer must place `psql -s practice` at the shell and `\\i lesson.sql` inside psql. Equivalent option ordering accepted if valid; the backslash command must not be presented as SQL.",
        "At the shell: `psql -s practice`. At the psql prompt: `\\i lesson.sql`."
      ),
      multipleChoice(
        "client-help-surface",
        "At an interactive `psql` prompt, which input displays help for psql's own backslash commands?",
        ["`\\?`", "`\\h`", "`SELECT help;`", "`psql --help`"],
        0,
        "The `\\?` meta-command shows help for psql's backslash commands; `\\h` is SQL syntax help."
      ),
      written(
        "default-connection-database",
        "PostgreSQL role `nora` runs `psql` without a database argument. Under the tutorial's stated default, which database does the client request, and which command would make database `practice` explicit instead?",
        "The response must identify `nora` as the default requested database name and give `psql practice` as the explicit alternative.",
        "With no argument, psql requests database `nora`, matching the user/role name. `psql practice` explicitly requests practice instead."
      ),
      written(
        "review-case-rule",
        "During delayed review, compare unquoted `SELECT City FROM Logs;` with `select city from logs;`. Under the tutorial's stated case rule, explain why keyword capitalization alone does not change the command, and name the boundary that would preserve identifier case.",
        "The answer must state that unquoted keywords and identifiers are case-insensitive and that double-quoting an identifier is the case-preserving boundary. It need not predict schema-specific lookup beyond that rule.",
        "Changing SELECT to select does not change the unquoted command's meaning. Unquoted identifiers are also case-insensitive; a double-quoted identifier such as `\"City\"` preserves its case."
        ,true
      ),
      multipleChoice(
        "review-exit",
        "During delayed review, which input exits an interactive `psql` session and returns to the command shell?",
        ["`DROP psql;`", "`\\q`", "`exit database;`", "`SELECT quit;`"],
        1,
        "The `psql` meta-command `\\q` exits the interactive client.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-database-creation"],
    tags: ["postgresql", "psql", "sql-syntax"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §1.4 Accessing a Database, paragraphs 1-11",
        source_atom: "`psql database` opens the interactive client, an omitted database name defaults to the user name, SQL can be entered at its prompt, and `\\h`, `\\?`, and `\\q` are backslash meta-commands.",
        learner_action: "Classify a supplied input by command surface and predict whether it queries, requests client help, or exits.",
      },
      {
        source_anchor: "PostgreSQL 18 §2.1 Introduction, tutorial script instructions",
        source_atom: "`psql -s mydb` uses single-step mode and `\\i basics.sql` asks psql to read commands from a file; source-distribution build steps merely prepare optional tutorial scripts.",
        learner_action: "Place launch options and script-loading commands at their correct shell or psql surface.",
      },
      {
        source_anchor: "PostgreSQL 18 §2.3 Creating a New Table, paragraphs 2-3",
        source_atom: "A semicolon terminates an SQL command, whitespace is flexible, `--` begins a line comment, and unquoted keywords and identifiers are case-insensitive while double quotes preserve identifier case.",
        learner_action: "Repair or classify a multiline SQL input using its terminator, comment boundary, and quoting convention.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §§1.4, 2.1, 2.3",
      relationship: "Three interpreters recognize different command forms and termination rules.",
      meaningful_visual: false,
      representation: "A Markdown mapping table and language-tagged shell/SQL snippets",
      learner_action: "Map each literal command to the surface that interprets it.",
      reason: "Exact prefix and terminator characters are the evidence; a table plus literal code preserves them more accurately than a diagram.",
      text_alternative: "The mapping table is the accessible primary representation.",
    },
    terms: [
      {
        term: "psql meta-command",
        first_learner_visible_use: "command-surfaces mapping table",
        classification: "defined-locally",
        definition_or_prerequisite: "The table defines it by the leading backslash and supplies four concrete commands with effects.",
      },
      {
        term: "identifier",
        first_learner_visible_use: "command-surfaces exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is used for SQL names and immediately contrasted between unquoted case-insensitive and double-quoted case-preserving forms; later table definitions instantiate names.",
      },
    ],
  }),

  lesson({
    id: "postgresql-relational-table-shape",
    title: "Relational Table Structure",
    summary: "Interpret a table row by aligning each value with the table's fixed named columns and declared types.",
    kpTitle: "Every row conforms to the table schema",
    exposition: lines(
      "PostgreSQL is a relational database management system: it manages data stored in **relations**, which this tutorial treats as tables. A table has a name and a fixed ordered list of named columns. Each column has a data type that constrains the kind of value it stores.",
      "",
      "Every row in one table uses that same column structure. The column order tells you which value occupies which field when a row is shown positionally. Row order is different: SQL does not guarantee which row appears first unless a query explicitly requests sorting."
    ),
    examples: [
      lines(
        "Table `measurements` has columns `(station text, taken_on date, value real)`. The row `('ridge', '2026-05-03', 7.5)` means station = ridge, taken_on = 2026-05-03, and value = 7.5 because the values align with the fixed column order and types. It does not imply that this row will display before another row."
      ),
      lines(
        "Table `badges` has columns `(badge_id int, label varchar(40))`. The tuple `('helper', 12)` is misaligned: text is offered for the integer identifier and a number for the text label. Reordering it to `(12, 'helper')` matches the declared structure."
      ),
    ],
    problems: [
      multipleChoice(
        "align-values",
        "Table `trips` has columns `(trip_id int, destination text, distance real)`. Which tuple aligns with those columns and types?",
        ["`('coast', 14, 82.5)`", "`(14, 'coast', 82.5)`", "`(82.5, 'coast', 14)`", "`(14, 82.5, 'coast')`"],
        1,
        "The integer 14 aligns with trip_id, text coast with destination, and real 82.5 with distance."
      ),
      written(
        "interpret-row",
        "Table `checkouts` declares `(member text, item_id int, due_date date)`. Interpret the row `('Lin', 204, '2026-08-12')` by naming each column's value.",
        "The answer must map Lin to member, 204 to item_id, and 2026-08-12 to due_date. Equivalent prose or a labeled tuple is acceptable.",
        "member = Lin; item_id = 204; due_date = 2026-08-12."
      ),
      multipleChoice(
        "same-shape",
        "Table `samples` has columns `(code text, mass real)`. Which proposed second row violates the table's shared shape?",
        ["`('A2', 4.1)`", "`('B7', 3.8)`", "`('C9', 2.6, 'dry')`", "`('D4', 5.0)`"],
        2,
        "The C9 tuple supplies an undeclared third value, unlike the fixed two-column structure used by every row."
      ),
      written(
        "row-order-boundary",
        "A table contains rows for ticket 3 and ticket 9. No query sorting has been requested. A teammate claims ticket 3 must display first because it was inserted first. Evaluate only the guarantee supported by the tutorial.",
        "The response must reject a guaranteed row order and state that explicit sorting is needed to guarantee which row displays first. It may note that a particular execution can happen to show either order.",
        "The claim is unsupported. SQL does not guarantee table-row display order without an explicit sort, so ticket 3 may happen to appear first but is not promised to do so."
      ),
      written(
        "review-repair-tuple",
        "During delayed review, table `rooms` declares `(room_no int, occupied text)`. Repair the misaligned tuple `('yes', 310)` while preserving its intended room number and occupied value.",
        "The response must produce `(310, 'yes')` or an explicitly column-labeled equivalent, with the integer under room_no and text under occupied.",
        "`(310, 'yes')`, so room_no receives 310 and occupied receives yes."
        ,true
      ),
      multipleChoice(
        "review-relation",
        "During delayed review, which object is the named collection of rows that share one fixed set of named columns?",
        ["A client connection", "A table (relation)", "A database cluster", "A shell path"],
        1,
        "The tutorial uses relation as the mathematical term underlying a table, the named collection of same-shaped rows.",
        true
      ),
    ],
    keyPrerequisites: [],
    tags: ["postgresql", "relational-model", "tables"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.2 Concepts, paragraphs 1-2",
        source_atom: "PostgreSQL manages relations (tables); each named table contains rows that share a fixed ordered set of named, typed columns.",
        learner_action: "Align a concrete tuple with its declared columns and diagnose a shape or type mismatch.",
      },
      {
        source_anchor: "PostgreSQL 18 §2.2 Concepts, paragraph 2",
        source_atom: "Column order is fixed within a row, but SQL does not guarantee table-row order unless display sorting is requested.",
        learner_action: "Reject an unsupported claim about which unsorted row must display first.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.2 Concepts",
      relationship: "A row's positional values align one-to-one with a table's named typed columns.",
      meaningful_visual: false,
      representation: "Markdown schema tuples and row-to-column mappings",
      learner_action: "Align each value with the column above it and detect a mismatch.",
      reason: "For a two- or three-column relation, a literal schema plus labeled tuple is more precise and accessible than a separate diagram; the larger containment hierarchy is visualized in the preceding lesson.",
      text_alternative: "The schemas and positional mappings are already expressed as literal text.",
    },
    terms: [
      {
        term: "relation",
        first_learner_visible_use: "relational-table exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The same sentence identifies relation as the mathematical term used here for a table.",
      },
      {
        term: "relational database management system",
        first_learner_visible_use: "relational-table exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "It is immediately defined operationally as a system managing data stored in relations/tables.",
      },
    ],
  }),

  lesson({
    id: "postgresql-table-definition",
    title: "Typed Table Definitions",
    summary: "Construct a `CREATE TABLE` statement whose column names and data types match a supplied record design.",
    kpTitle: "CREATE TABLE binds each named column to a value type",
    exposition: lines(
      "`CREATE TABLE` defines a table name followed by comma-separated column definitions inside parentheses. Each definition pairs a column name with a data type:",
      "",
      "```sql",
      "CREATE TABLE readings (",
      "    site varchar(40),",
      "    low_temp int,",
      "    rainfall real,",
      "    observed_on date",
      ");",
      "```",
      "",
      "Common tutorial types include `int`, `smallint`, `real`, `double precision`, `char(N)`, `varchar(N)`, `date`, `time`, `timestamp`, and `interval`. PostgreSQL also supplies types such as `point` and permits user-defined types, so a type name is not generally a reserved keyword. Choose a type that preserves the supplied kind of value; `varchar(40)` stores character strings up to 40 characters, while `int` stores ordinary integers."
    ),
    examples: [
      lines(
        "A trail log needs a short text name, an integer elevation, and a calendar date. The aligned definition is:",
        "",
        "```sql",
        "CREATE TABLE trail_log (",
        "    trail varchar(60),",
        "    elevation int,",
        "    visited_on date",
        ");",
        "```",
        "",
        "The column order now supplies the positional shape for future rows."
      ),
      lines(
        "A landmark needs a name and a coordinate pair. PostgreSQL's `point` type expresses the pair directly: `CREATE TABLE landmarks (name varchar(80), location point);`. This type is PostgreSQL-specific rather than one of the listed standard SQL types."
      ),
    ],
    problems: [
      written(
        "construct-table",
        "Write a `CREATE TABLE` statement for table `films` with columns `title` limited to 120 characters, `release_year` as an integer, and `rating` as a single-precision floating-point value.",
        "The statement must name `films`, define title as `varchar(120)`, release_year as `int`, and rating as `real`, with valid commas, parentheses, and a terminating semicolon. Harmless whitespace and keyword capitalization variations are acceptable.",
        "```sql\nCREATE TABLE films (\n    title varchar(120),\n    release_year int,\n    rating real\n);\n```"
      ),
      multipleChoice(
        "choose-date-type",
        "A column must store calendar values such as `2026-10-04` without representing them as arbitrary text. Which tutorial type best matches?",
        ["`date`", "`point`", "`int`", "`interval`"],
        0,
        "The tutorial identifies `date` as the type for calendar dates; the other choices represent coordinates, integers, or durations."
      ),
      written(
        "repair-comma",
        "Repair this definition so it creates three columns with the stated types: `CREATE TABLE bins (bin_id int label varchar(30), capacity real);`",
        "The repair must insert the missing comma between `bin_id int` and `label varchar(30)` while preserving all three names and types. Accept any harmless formatting and keyword case.",
        "`CREATE TABLE bins (bin_id int, label varchar(30), capacity real);`"
      ),
      multipleChoice(
        "type-boundary",
        "Which definition best preserves a coordinate pair as the PostgreSQL-specific type introduced in the tutorial?",
        ["`location date`", "`location point`", "`location int`", "`location interval`"],
        1,
        "The PostgreSQL-specific `point` type stores the coordinate-pair value described in the source."
      ),
      written(
        "review-schema",
        "During delayed review, define table `appointments` with `patient` as text up to 80 characters, `starts_at` as a timestamp, and `duration` as an interval.",
        "The answer must give a valid `CREATE TABLE appointments` statement using `varchar(80)`, `timestamp`, and `interval` on the requested columns. Equivalent formatting is accepted.",
        "```sql\nCREATE TABLE appointments (\n    patient varchar(80),\n    starts_at timestamp,\n    duration interval\n);\n```",
        true
      ),
      multipleChoice(
        "review-user-type",
        "During delayed review, an extension defines a custom type named `mood`. Under the tutorial's stated rule about type names, which column definition can use it?",
        ["`status AS mood`", "`status TYPE mood`", "`status mood`", "`mood(status)`"],
        2,
        "Column definitions pair a name with a type name, and PostgreSQL permits user-defined type names such as `mood`.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-relational-table-shape"],
    tags: ["postgresql", "sql", "ddl", "tables"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.3 Creating a New Table, paragraphs 1 and 4-6",
        source_atom: "`CREATE TABLE` names a table and its named typed columns; the tutorial surveys standard types, PostgreSQL's `point`, and extensible user-defined types.",
        learner_action: "Construct or repair a table definition whose types match a supplied record design.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.3 Creating a New Table",
      relationship: "Each record field maps exactly to a column name and a data type inside one SQL definition.",
      meaningful_visual: false,
      representation: "Language-tagged SQL blocks aligned one column definition per line",
      learner_action: "Compare the requested fields against the names and types in the literal statement.",
      reason: "Exact SQL punctuation and type spellings are the object of inspection, so formatted code is clearer than a diagram.",
      text_alternative: "The code blocks are selectable text and each mapping is explained in prose.",
    },
    terms: [
      {
        term: "CREATE TABLE",
        first_learner_visible_use: "table-definition exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as the SQL statement that names a table and its typed columns; a full statement follows.",
      },
      {
        term: "varchar(N)",
        first_learner_visible_use: "table-definition code block",
        classification: "defined-locally",
        definition_or_prerequisite: "The final exposition sentence defines `varchar(40)` as character strings up to 40 characters, generalizing N as the limit.",
      },
    ],
  }),

  lesson({
    id: "postgresql-row-insertion",
    title: "Column-Aware Row Insertion",
    summary: "Write an `INSERT` that aligns each literal with its intended column even when order changes or a value is unknown.",
    kpTitle: "An explicit INSERT column list controls value alignment",
    exposition: lines(
      "`INSERT INTO table VALUES (...)` adds one row by matching values to the table's declared column order. Simple numeric literals can be unquoted; text, dates, and coordinate-pair inputs are normally enclosed in single quotes. This course uses the unambiguous date form `YYYY-MM-DD`.",
      "",
      "An explicit column list makes the mapping visible:",
      "",
      "```sql",
      "INSERT INTO readings (observed_on, site, high_temp)",
      "VALUES ('2026-06-02', 'north', 71);",
      "```",
      "",
      "The listed columns may differ from table order. A column may be omitted when its value is unknown and the table permits that omission. Explicit lists are safer when a schema evolves because the statement records its intended mapping."
    ),
    examples: [
      lines(
        "Table `deliveries` is `(code text, arrived_on date, weight real)`. The statement `INSERT INTO deliveries (weight, code, arrived_on) VALUES (4.5, 'BX7', '2026-03-14');` stores code BX7, date 2026-03-14, and weight 4.5 even though the explicit list uses a different order."
      ),
      lines(
        "Table `readings` allows an unknown `rainfall`. `INSERT INTO readings (site, low_temp, high_temp, observed_on) VALUES ('east', 40, 55, '2026-04-09');` leaves rainfall unspecified rather than inventing a numeric zero, which would assert a known measurement."
      ),
    ],
    problems: [
      written(
        "explicit-order",
        "Table `pets` has columns `(name text, adopted_on date, age int)`. Write an `INSERT` whose explicit column list is `(age, name, adopted_on)` and whose values store age 4, name Miso, and date 2026-01-20.",
        "The answer must use the requested explicit order and align values as `(4, 'Miso', '2026-01-20')`. Accept equivalent SQL whitespace and keyword case.",
        "`INSERT INTO pets (age, name, adopted_on) VALUES (4, 'Miso', '2026-01-20');`"
      ),
      multipleChoice(
        "quote-literals",
        "For columns `(label text, quantity int, counted_on date)`, which value list follows the tutorial's literal conventions?",
        ["`(tools, '8', 2026-02-03)`", "`('tools', 8, '2026-02-03')`", "`(\"tools\", 8, \"2026-02-03\")`", "`('tools', 'eight', '03/02/26')`"],
        1,
        "Text and the unambiguous date are single-quoted, while the simple integer literal is unquoted."
      ),
      written(
        "unknown-not-zero",
        "Table `rain_log` allows column `amount real` to be unknown. Write an `INSERT` for station `hill` on `2026-05-11` that omits `amount` instead of recording zero.",
        "The answer must explicitly list only station and observed_on (in either list order with matching values) and must not insert 0 for amount.",
        "`INSERT INTO rain_log (station, observed_on) VALUES ('hill', '2026-05-11');`"
      ),
      multipleChoice(
        "diagnose-mapping",
        "Table `scores` is `(player text, points int)`. What is wrong with `INSERT INTO scores (points, player) VALUES ('Rae', 12);`?",
        ["The explicit column list is forbidden", "The values are aligned to the opposite requested columns", "The semicolon makes two rows", "The table name must be single-quoted"],
        1,
        "The explicit list says the first value is points and the second is player, but text Rae and integer 12 are reversed for those targets."
      ),
      written(
        "review-point",
        "During delayed review, table `markers` has columns `(name text, location point)`. Write an explicit-column `INSERT` for marker `oak` at coordinate pair `(3.0, -2.0)` using the tutorial's quoted input convention for a point.",
        "The answer must target name and location and provide `'oak'` plus the quoted coordinate-pair string `'(3.0, -2.0)'`. Harmless spacing variations are acceptable.",
        "`INSERT INTO markers (name, location) VALUES ('oak', '(3.0, -2.0)');`",
        true
      ),
      multipleChoice(
        "review-evolution",
        "During delayed review, why is `INSERT INTO crates (code, mass) VALUES ('C8', 12.3);` more resilient to a later added column than a positional insert with no column list?",
        ["It prevents every schema change", "It records which supplied value belongs to which named column", "It converts text to numbers automatically", "It sorts inserted rows"],
        1,
        "The explicit list preserves the intended value-to-column mapping even when the table gains another column.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-table-definition"],
    tags: ["postgresql", "sql", "insert"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.4 Populating a Table With Rows, paragraphs 1-6",
        source_atom: "`INSERT` adds rows; nonnumeric literals are normally single-quoted, the tutorial uses an unambiguous date format, and explicit column lists permit reordered or omitted columns while making mappings clear.",
        learner_action: "Construct or repair an insertion whose explicit column list aligns each fresh literal with its intended field.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.4 Populating a Table With Rows",
      relationship: "The nth listed column receives the nth supplied value, independently of the table's declaration order.",
      meaningful_visual: false,
      representation: "Aligned SQL column and value lists plus labeled row interpretations",
      learner_action: "Pair each column-list position with the value in the same position.",
      reason: "The exact positional correspondence is most inspectable in the two literal SQL lists; a connector diagram would duplicate them without adding structure.",
      text_alternative: "The example explicitly labels the stored value for each column.",
    },
    terms: [
      {
        term: "INSERT",
        first_learner_visible_use: "row-insertion exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as adding one row and explains positional matching.",
      },
      {
        term: "literal",
        first_learner_visible_use: "row-insertion exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence instantiates literals as the numeric, text, date, and coordinate values written directly in SQL.",
      },
    ],
  }),

  lesson({
    id: "postgresql-bulk-copy",
    title: "Server-Side Bulk Loading",
    summary: "Choose `COPY` for a compatible flat file and verify server visibility, field order, delimiters, and unknown-value markers.",
    kpTitle: "COPY trades row-by-row flexibility for efficient server-read file loading",
    exposition: lines(
      "`COPY table FROM 'path'` can load many rows from a flat-text file faster than issuing many `INSERT` statements because PostgreSQL optimizes the bulk operation. The tradeoff is less per-row flexibility: the file must follow the expected column and delimiter layout.",
      "",
      "In the tutorial form, the PostgreSQL backend—the server-side process—reads the file. Therefore the path must be available on the server host, not merely on the client. In the shown tab-separated input, `\\N` represents an unknown (null) value; it is not the two-character text that should be stored."
    ),
    examples: [
      lines(
        "Server `db-2` can read `/srv/imports/stocks.tsv`. Table `stocks` expects `(sku text, quantity int, checked_on date)`, and each file line supplies those three tab-separated fields. `COPY stocks FROM '/srv/imports/stocks.tsv';` is appropriate because the server sees the path and the file layout matches the table."
      ),
      lines(
        "A tab-separated line is `K9<TAB>\\N<TAB>2026-06-01`. For columns `(sku, quantity, checked_on)`, COPY stores K9, an unknown quantity, and the given date. Replacing `\\N` with `0` would change the claim from ‘unknown’ to a known zero."
      ),
    ],
    problems: [
      multipleChoice(
        "choose-copy",
        "A server-visible file contains 80,000 tab-separated rows in exactly the target table's column order. Which tutorial operation is designed for this bulk load?",
        ["`SELECT`", "`COPY ... FROM`", "`DROP TABLE`", "`ORDER BY`"],
        1,
        "COPY FROM is the tutorial's optimized operation for loading large, compatible flat-text data."
      ),
      written(
        "server-path",
        "A client on `desk-1` asks PostgreSQL on `db-1` to run `COPY visits FROM '/home/ana/visits.tsv';`. The file exists only on `desk-1`. Diagnose why this tutorial form fails and state the required path property.",
        "The answer must say the server-side backend reads the path, so the file must be present and readable at a path visible on db-1. It may suggest moving or exposing the file but need not name a transfer mechanism.",
        "The path is resolved by the backend on db-1, not by the client on desk-1. COPY needs the file to exist at a server-visible, readable path on db-1."
      ),
      multipleChoice(
        "null-marker",
        "In the tutorial's tab-separated COPY data, what value does field `\\N` represent?",
        ["The letter N", "A newline", "An unknown/null value", "The number zero"],
        2,
        "The tutorial uses `\\N` as the flat-file marker for an unknown/null field."
      ),
      written(
        "layout-check",
        "Table `meters` expects `(meter_id text, reading real, read_on date)`. A tab-separated file line is `2026-07-02<TAB>M4<TAB>18.6`. Explain the alignment defect before a positional COPY and give the corrected field order.",
        "The response must say the date is being offered to meter_id and subsequent fields are shifted, then give `M4<TAB>18.6<TAB>2026-07-02`.",
        "The file starts with read_on even though COPY expects meter_id first, so every field is shifted. The corrected line is `M4<TAB>18.6<TAB>2026-07-02`."
      ),
      multipleChoice(
        "review-tradeoff",
        "During delayed review, which case most strongly favors individual explicit-column INSERT statements over the tutorial's simple COPY form?",
        ["A million uniform rows already match the table layout", "Three rows each omit a different optional column and need visibly different mappings", "A server-readable tab-separated file matches every column", "A nightly file uses one stable layout"],
        1,
        "Per-row variation in omitted columns needs the mapping flexibility that explicit INSERT lists provide; simple COPY favors one uniform layout.",
        true
      ),
      written(
        "review-distinguish-zero",
        "During delayed review, a stock file uses `0` for one quantity and `\\N` for another. Explain the distinct database claims that the two fields make under the tutorial convention.",
        "The answer must interpret 0 as a known numeric zero and `\\N` as an unknown/null quantity; it must not treat them as interchangeable.",
        "`0` asserts that the known quantity is zero. `\\N` says the quantity is unknown or absent, so replacing either with the other would change the data's meaning."
        ,true
      ),
    ],
    keyPrerequisites: ["postgresql-row-insertion", "postgresql-client-server-session"],
    tags: ["postgresql", "sql", "copy", "bulk-loading"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.4 Populating a Table With Rows, paragraphs 7-9",
        source_atom: "`COPY` efficiently loads large flat-text files with less flexibility than `INSERT`; the backend reads a server-visible path, tab-separated fields follow the table layout, and `\\N` marks an unknown value.",
        learner_action: "Audit a bulk-load case for tool choice, server path visibility, field alignment, and null-marker meaning.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.4 Populating a Table With Rows",
      relationship: "A server-readable file's delimited fields map positionally into the target table, with a special unknown-value marker.",
      meaningful_visual: false,
      representation: "Language-tagged COPY statement and explicit `<TAB>` field rows",
      learner_action: "Align each delimited field to the target schema and distinguish `\\N` from numeric zero.",
      reason: "Literal delimiters, path text, and the `\\N` marker are the assessed evidence; structured code is less ambiguous than a pictorial file icon.",
      text_alternative: "The field order and server-path requirement are fully stated in text.",
    },
    terms: [
      {
        term: "COPY",
        first_learner_visible_use: "bulk-copy exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The first paragraph defines it as PostgreSQL's optimized flat-file bulk-loading operation and states its flexibility tradeoff.",
      },
      {
        term: "backend",
        first_learner_visible_use: "bulk-copy exposition, paragraph 2",
        classification: "covered-by-prerequisite",
        definition_or_prerequisite: "The exposition equates backend with server-side process, already modeled by postgresql-client-server-session-core.",
      },
      {
        term: "null",
        first_learner_visible_use: "bulk-copy exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is immediately glossed as an unknown value and contrasted with known zero in examples and problems.",
      },
    ],
  }),

  lesson({
    id: "postgresql-table-removal",
    title: "Table Removal Boundaries",
    summary: "Choose `DROP TABLE` only when the intended target is the table object rather than selected rows or the containing database.",
    kpTitle: "DROP TABLE removes the named table object",
    exposition: lines(
      "`DROP TABLE table_name;` removes a table that is no longer needed or that will be recreated with a different definition. Its target boundary is the **table object**: the definition and the rows belonging to that table.",
      "",
      "Do not confuse object boundaries:",
      "",
      "| Intent | Operation introduced in the tutorial |",
      "| --- | --- |",
      "| remove a table object | `DROP TABLE table_name;` |",
      "| remove a database | shell command `dropdb database_name` |",
      "| remove selected rows but keep a table | later SQL command `DELETE ... WHERE ...` |",
      "",
      "The command must name the intended table; a placeholder such as `tablename` in documentation must be replaced with the actual identifier."
    ),
    examples: [
      lines(
        "Database `lab` contains tables `draft_results` and `members`. The schema for `draft_results` is wrong and the table will be rebuilt. `DROP TABLE draft_results;` removes that table object while leaving `members` and the containing `lab` database outside the command's named target."
      ),
      lines(
        "A request says, ‘Remove rows for canceled bookings but preserve the `bookings` table.’ `DROP TABLE bookings;` crosses the requested boundary by removing the table itself. A row-deletion operation with a condition is needed later instead."
      ),
    ],
    problems: [
      multipleChoice(
        "choose-object",
        "A disposable table `scratch_import` should be removed so it can be recreated with new columns. Which introduced command names the correct object boundary?",
        ["`DROP TABLE scratch_import;`", "`dropdb scratch_import`", "`DELETE DATABASE scratch_import;`", "`SELECT * FROM scratch_import;`"],
        0,
        "The stated target is a table object, so `DROP TABLE` with the actual table identifier is the matching operation."
      ),
      written(
        "preserve-neighbor",
        "Database `workshop` contains `temp_votes` and `participants`. Write the command to remove only the table object `temp_votes`, then name the neighboring table that is outside the command's target.",
        "The response must give `DROP TABLE temp_votes;` and identify `participants` as outside the named table target. It must not use `dropdb workshop`.",
        "`DROP TABLE temp_votes;`. The participants table is outside the target; the command names only temp_votes."
      ),
      multipleChoice(
        "diagnose-database-command",
        "A teammate wants to remove table `cache` from database `portal` but writes `dropdb portal`. What is the decisive mismatch?",
        ["`dropdb` targets the whole database rather than one table", "`dropdb` only sorts rows", "`cache` must be a numeric name", "SQL cannot contain semicolons"],
        0,
        "The shell command `dropdb portal` targets the containing database, which is broader than the requested table."
      ),
      written(
        "row-boundary",
        "The intent is ‘remove records whose status is expired, but keep table `tokens` and its other rows.’ Explain why `DROP TABLE tokens;` cannot satisfy that intent.",
        "The response must say DROP TABLE removes the table object rather than selecting rows by status, so it cannot preserve the remaining rows and definition. It may mention a conditional DELETE as the later matching operation.",
        "DROP TABLE has no row condition and targets the tokens table itself. It would not keep the definition and non-expired rows; a conditional row-deletion statement is required."
      ),
      written(
        "review-placeholder",
        "During delayed review, documentation shows `DROP TABLE tablename;`, and the actual obsolete table is `old_prices`. Write the executable SQL statement and explain the substitution.",
        "The answer must give `DROP TABLE old_prices;` and state that the documentation placeholder is replaced by the real table identifier.",
        "`DROP TABLE old_prices;`. `tablename` describes the identifier slot; old_prices is the actual object to name."
        ,true
      ),
      multipleChoice(
        "review-recreate",
        "During delayed review, which intent matches the tutorial's stated reason to use `DROP TABLE samples;`?",
        ["Display samples in a stable order", "Remove the samples table so it can be recreated differently", "Keep the table while deleting one city", "Create a new database named samples"],
        1,
        "The tutorial introduces DROP TABLE for a table no longer needed or one that will be recreated with a different definition.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-table-definition"],
    tags: ["postgresql", "sql", "ddl", "safety"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.3 Creating a New Table, final paragraph",
        source_atom: "`DROP TABLE tablename;` removes a table that is no longer needed or will be recreated differently.",
        learner_action: "Choose or reject a DROP TABLE statement by comparing its table-object target with a fresh removal intent.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.3 Creating a New Table, final paragraph",
      relationship: "Table, row, and database removal operations act at different object boundaries.",
      meaningful_visual: false,
      representation: "A Markdown intent-to-operation table with literal commands",
      learner_action: "Match the requested object boundary to the operation that names it.",
      reason: "The exact nouns and command spellings form a small finite mapping best inspected as a table.",
      text_alternative: "The mapping table is the primary representation.",
    },
    terms: [
      {
        term: "DROP TABLE",
        first_learner_visible_use: "table-removal exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines the command as removing the named table object and its contents.",
      },
    ],
  }),

  lesson({
    id: "postgresql-select-list",
    title: "Constructing Result Columns",
    summary: "Write a `SELECT` list that returns only the requested columns or calculated expressions with useful result labels.",
    kpTitle: "The SELECT list constructs each output column",
    exposition: lines(
      "A query retrieves data. In `SELECT ... FROM ...`, the **select list** states which columns or expressions to return, and the table list after `FROM` states where rows come from.",
      "",
      "`SELECT * FROM parcels;` uses `*` as shorthand for every column. This is convenient for an off-the-cuff inspection, but explicit columns are safer in production because adding a table column would otherwise change the query's result shape.",
      "",
      "A select-list item can be an expression, not only a stored column. `AS` gives the result a label:",
      "",
      "```sql",
      "SELECT item, quantity * unit_price AS subtotal",
      "FROM order_lines;",
      "```",
      "",
      "`AS` is optional in the syntax shown by the tutorial, but an explicit label makes a calculated result easier to interpret."
    ),
    examples: [
      lines(
        "Table `runs` is `(athlete text, lap1 real, lap2 real)`. The query `SELECT athlete, lap1 + lap2 AS total_time FROM runs;` emits two result columns: the stored athlete and a calculated total_time for every source row. It does not return the two separate lap columns."
      ),
      lines(
        "An application contract expects exactly `(sku, price)`. `SELECT * FROM products;` happens to match while the table has two columns, but adding `internal_note` would silently change the result. `SELECT sku, price FROM products;` preserves the contract's requested shape."
      ),
    ],
    problems: [
      written(
        "calculate-column",
        "Table `lines` has columns `(product text, units int, price real)`. Write a query that returns product and the calculated `units * price` labeled `line_total` for every row.",
        "The answer must select product and `units * price AS line_total` from lines. Equivalent multiplication parentheses, whitespace, and keyword case are acceptable.",
        "`SELECT product, units * price AS line_total FROM lines;`"
      ),
      multipleChoice(
        "explicit-contract",
        "An API must always return only `account_id` and `balance` from table `accounts`, even if columns are later added. Which select list preserves that result shape?",
        ["`SELECT * FROM accounts;`", "`SELECT account_id, balance FROM accounts;`", "`SELECT accounts FROM account_id, balance;`", "`SELECT AS account_id balance;`"],
        1,
        "Naming the two contract columns explicitly prevents added table columns from entering the result."
      ),
      written(
        "repair-source",
        "A learner writes `SELECT title, pages;` to retrieve those fields from table `books`. Repair the statement by supplying the missing source table.",
        "The answer must add `FROM books` and terminate the query. Harmless formatting and keyword case variations are accepted.",
        "`SELECT title, pages FROM books;`"
      ),
      multipleChoice(
        "expression-meaning",
        "For each row of `(low_temp, high_temp)`, which select-list item returns their arithmetic midpoint under the integer expression used in the tutorial?",
        ["`low_temp, high_temp AS midpoint`", "`(high_temp + low_temp) / 2 AS midpoint`", "`midpoint FROM low_temp + high_temp`", "`AVG * low_temp`"],
        1,
        "The expression adds the two row values, divides by 2, and labels the calculated output midpoint."
      ),
      multipleChoice(
        "optional-as",
        "Which select-list item uses the tutorial's optional-AS form to label `quantity * price` as `total`?",
        ["`quantity * price total`", "`quantity * price FROM total`", "`AS quantity * price total`", "`total = quantity * price`"],
        0,
        "The tutorial permits the output label directly after the expression; writing `AS total` would be the clearer equivalent."
      ),
      written(
        "review-rename",
        "During delayed review, table `shipments` stores column `mass_kg`, but a report requires the output label `weight`. Write a query returning `shipment_id` plus that renamed output column for every row.",
        "The answer must select shipment_id and `mass_kg AS weight` from shipments. It need not rename the stored column itself.",
        "`SELECT shipment_id, mass_kg AS weight FROM shipments;`",
        true
      ),
      multipleChoice(
        "review-star-boundary",
        "During delayed review, which use of `SELECT *` best matches the tutorial's stated boundary?",
        ["A fixed production API whose result columns must never expand", "An off-the-cuff inspection where all current columns are intentionally wanted", "A query that must calculate one labeled expression", "A guarantee that rows are sorted"],
        1,
        "The tutorial accepts star as convenient for off-the-cuff queries while warning against production result-shape dependence.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-relational-table-shape"],
    tags: ["postgresql", "sql", "select", "projection"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.5 Querying a Table, paragraphs 1-4 and footnote 2",
        source_atom: "`SELECT` retrieves rows; its select list determines output columns, `FROM` names source tables, `*` means all columns, expressions can compute outputs, and `AS` labels them.",
        learner_action: "Construct a select list that returns a fresh requested result shape and calculated value.",
      },
      {
        source_anchor: "PostgreSQL 18 §2.5 Querying a Table, footnote 2",
        source_atom: "`SELECT *` is useful for ad hoc inspection but is poor production style when schema changes must not alter the result shape.",
        learner_action: "Choose explicit columns when a supplied interface requires a stable result contract.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.5 Querying a Table",
      relationship: "Each select-list item maps a stored column or row expression to one output column.",
      meaningful_visual: false,
      representation: "SQL code blocks paired with explicit source-to-output column lists",
      learner_action: "Trace each select-list item into the resulting output schema.",
      reason: "Exact expression and alias syntax is clearer in code; the source-to-output mapping has only two or three fields and is stated directly.",
      text_alternative: "All mappings are described in selectable text.",
    },
    terms: [
      {
        term: "select list",
        first_learner_visible_use: "select-list exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as the portion that names returned columns or expressions.",
      },
      {
        term: "alias",
        first_learner_visible_use: "representation-ledger discussion only; learner text uses label",
        classification: "defined-locally",
        definition_or_prerequisite: "Learner-facing exposition defines `AS` operationally as giving a result column a label; problems use that form.",
      },
    ],
  }),

  lesson({
    id: "postgresql-where-filter",
    title: "Selecting Rows by Truth Conditions",
    summary: "Construct and evaluate a `WHERE` condition so that exactly the rows making it true are returned.",
    kpTitle: "WHERE keeps only rows whose Boolean condition is true",
    exposition: lines(
      "A `WHERE` clause is an optional query qualification: it evaluates a **Boolean expression**, meaning a condition whose result is true or false, for each candidate row. Only rows for which the condition is true remain.",
      "",
      "Comparisons such as `=`, `>`, and `<` produce truth values. `AND` requires both connected conditions to be true; `OR` requires at least one; `NOT` reverses a condition's truth value.",
      "",
      "```sql",
      "SELECT task_id, priority",
      "FROM tasks",
      "WHERE status = 'open' AND priority > 3;",
      "```",
      "",
      "Read the condition against one row at a time. Do not keep a row merely because one half of an `AND` is true."
    ),
    examples: [
      lines(
        "Rows are `(A, open, 5)`, `(B, closed, 8)`, and `(C, open, 2)` for `(task_id, status, priority)`. Under `status = 'open' AND priority > 3`, A passes both tests. B fails status; C fails priority. The result contains A only."
      ),
      lines(
        "For scores 58, 71, and 93, `score < 60 OR score > 90` keeps 58 and 93. The middle score satisfies neither side. Changing OR to AND would keep no row because one number cannot be below 60 and above 90 simultaneously."
      ),
    ],
    problems: [
      multipleChoice(
        "evaluate-and",
        "Rows are `(P1, east, 12)`, `(P2, west, 18)`, `(P3, east, 20)` for `(id, region, units)`. Which IDs satisfy `region = 'east' AND units >= 15`?",
        ["P1 only", "P2 only", "P3 only", "P1 and P3"],
        2,
        "P3 is east and has 20 units; P1 misses the numeric boundary and P2 misses the region condition."
      ),
      written(
        "construct-filter",
        "Write a query returning `name` from table `plants` only for rows whose `sun_hours` is greater than 6 and whose `indoor` text value equals `'no'`.",
        "The answer must select name from plants with both supplied conditions joined by AND. Equivalent condition order and harmless formatting are acceptable.",
        "`SELECT name FROM plants WHERE sun_hours > 6 AND indoor = 'no';`"
      ),
      multipleChoice(
        "or-boundary",
        "Which condition keeps a parcel when its status is `delayed` or its weight is above 20, including a delayed parcel of weight 4?",
        ["`status = 'delayed' AND weight > 20`", "`status = 'delayed' OR weight > 20`", "`NOT status = 'delayed'`", "`weight = 20`"],
        1,
        "OR keeps a row when either supplied condition is true, so delayed status alone is sufficient for the weight-4 parcel."
      ),
      written(
        "diagnose-not",
        "A query should return every row except those with `state = 'archived'`. A learner writes `WHERE state = 'archived'`. Diagnose the truth-condition reversal and repair it using `NOT`.",
        "The answer must explain that the original keeps the excluded rows and give a condition equivalent to `WHERE NOT state = 'archived'`. Accept `state <> 'archived'` only if the explanation still demonstrates the requested NOT relationship.",
        "The original condition is true exactly for archived rows, so it selects the opposite set. Repair: `WHERE NOT state = 'archived'`."
      ),
      written(
        "review-evaluate",
        "During delayed review, evaluate `temperature < 0 OR alert = 'yes'` for rows `(R1, -2, 'no')`, `(R2, 4, 'yes')`, and `(R3, 3, 'no')`. List the kept IDs and justify each decision.",
        "The answer must keep R1 by the temperature branch and R2 by the alert branch, exclude R3 because both are false, and accept either output order.",
        "R1 and R2 remain. R1 is below zero; R2 has alert yes. R3 is above zero and has alert no, so neither OR branch is true."
        ,true
      ),
      multipleChoice(
        "review-equality",
        "During delayed review, rows have quantities 4, 5, and 6. Which values satisfy `NOT quantity > 5` under ordinary numeric comparison?",
        ["6 only", "5 and 6", "4 and 5", "4 only"],
        2,
        "`quantity > 5` is true only for 6, so NOT reverses it and keeps 4 and 5.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-select-list"],
    tags: ["postgresql", "sql", "where", "boolean"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.5 Querying a Table, qualification paragraphs",
        source_atom: "`WHERE` evaluates a Boolean condition per row and returns only true rows; `AND`, `OR`, and `NOT` combine or reverse conditions.",
        learner_action: "Evaluate or construct a fresh row filter, including a confusable Boolean boundary.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.5 Querying a Table, WHERE example",
      relationship: "Each candidate row produces true or false under the condition, and only true rows flow to the result.",
      meaningful_visual: false,
      representation: "Small row tables with explicit per-row truth traces and formatted SQL",
      learner_action: "Evaluate every condition component against each supplied row.",
      reason: "For two or three rows, an explicit truth trace exposes AND/OR errors more clearly than a separate flow diagram.",
      text_alternative: "Every row decision is given in prose.",
    },
    terms: [
      {
        term: "Boolean expression",
        first_learner_visible_use: "WHERE exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The same sentence defines it as a condition with a true-or-false result, followed by comparison examples.",
      },
      {
        term: "qualification",
        first_learner_visible_use: "WHERE exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "It is immediately equated with the optional WHERE clause that restricts candidate rows.",
      },
    ],
  }),

  lesson({
    id: "postgresql-ordering",
    title: "Deterministic Result Ordering",
    summary: "Choose enough `ORDER BY` keys to guarantee the requested order, including the order of tied rows.",
    kpTitle: "ORDER BY guarantees only the key sequence it explicitly states",
    exposition: lines(
      "SQL does not guarantee result-row order unless a query has `ORDER BY`. `ORDER BY city` sorts by city, but rows sharing the same city are tied: their relative order remains unspecified.",
      "",
      "Add another key when the display contract must break ties:",
      "",
      "```sql",
      "SELECT city, low_temp",
      "FROM readings",
      "ORDER BY city, low_temp;",
      "```",
      "",
      "Keys are applied from left to right. The second key orders rows only within groups tied on the first. Do not infer a stable tie order from one observed run."
    ),
    examples: [
      lines(
        "Rows `(Oslo, 7)`, `(Lima, 9)`, `(Oslo, 2)` sorted by `ORDER BY city, score` become `(Lima, 9)`, `(Oslo, 2)`, `(Oslo, 7)`. City determines the main groups; score breaks the Oslo tie."
      ),
      lines(
        "A report uses `ORDER BY department` and happens to display two Sales employees alphabetically. Because employee is not a sort key, that internal order is not guaranteed. `ORDER BY department, employee` expresses the missing requirement."
      ),
    ],
    problems: [
      written(
        "construct-tie-break",
        "Write a query returning `category`, `price`, and `item` from `catalog`, ordered first by category and then by price so equal-category rows have a defined numeric order.",
        "The answer must select the three fields from catalog and use `ORDER BY category, price` in that order. It need not add a third key because the prompt does not require ordering equal-price ties.",
        "`SELECT category, price, item FROM catalog ORDER BY category, price;`"
      ),
      multipleChoice(
        "predict-order",
        "Rows are `(B, 2)`, `(A, 5)`, `(B, 1)` for `(group_code, rank)`. What order is guaranteed by `ORDER BY group_code, rank`?",
        ["`(B,2), (B,1), (A,5)`", "`(A,5), (B,1), (B,2)`", "`(B,1), (A,5), (B,2)`", "The insertion order only"],
        1,
        "A sorts before B, then rank 1 sorts before rank 2 within the B group."
      ),
      written(
        "diagnose-tie",
        "A leaderboard requires athletes ordered by team and, within each team, by score. The query uses only `ORDER BY team`. Explain the missing guarantee and give the corrected clause.",
        "The answer must state that same-team rows are tied and may appear in either order, then give `ORDER BY team, score` (ascending by default)."
        ,"Same-team athletes have no requested tie-break key, so their relative order is unspecified. Use `ORDER BY team, score`."
      ),
      multipleChoice(
        "no-sort-guarantee",
        "A query has no `ORDER BY` and returned IDs 1, 2, 3 in one test. Which claim is supported?",
        ["Every later run must return 1, 2, 3", "The result happened to use that order, but SQL does not guarantee it", "Rows are automatically sorted by the first column", "Insertion order is part of SELECT syntax"],
        1,
        "An observed unsorted order is not a contractual guarantee; only ORDER BY states one."
      ),
      multipleChoice(
        "review-key-priority",
        "During delayed review, rows `(east, 9)`, `(west, 1)`, `(east, 3)` are sorted by `ORDER BY region, value`. Which row is first?",
        ["`(west, 1)`", "`(east, 9)`", "`(east, 3)`", "No row can be first"],
        2,
        "Region is the primary key, placing east before west; value then places 3 before 9 within east.",
        true
      ),
      written(
        "review-third-key",
        "During delayed review, a schedule must be deterministic by `day`, then `start_time`, then `room`. Write only the required `ORDER BY` clause and explain why all three keys are present.",
        "The answer must give `ORDER BY day, start_time, room` and explain that each later key breaks ties left by earlier keys. Equivalent formatting is accepted.",
        "`ORDER BY day, start_time, room`. Start time orders same-day rows, and room orders rows still tied on both day and start time."
        ,true
      ),
    ],
    keyPrerequisites: ["postgresql-select-list"],
    tags: ["postgresql", "sql", "order-by"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.5 Querying a Table, ORDER BY paragraphs",
        source_atom: "`ORDER BY` requests result sorting; one key leaves ties unspecified, while additional keys define order within earlier-key ties.",
        learner_action: "Predict a multi-key order or repair a query whose supplied keys do not satisfy a deterministic display contract.",
      },
      {
        source_anchor: "PostgreSQL 18 §2.2 Concepts, row-order note",
        source_atom: "SQL does not otherwise guarantee the order of rows within a table or result.",
        learner_action: "Reject a claim that one observed unsorted order must recur.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.5 Querying a Table, ORDER BY examples",
      relationship: "Sort keys apply lexicographically from left to right, with later keys resolving earlier ties.",
      meaningful_visual: false,
      representation: "Ordered row tuples with an explicit primary-key and tie-break trace",
      learner_action: "Group by the first key, then order each tied group by the next key.",
      reason: "The examples contain only three rows, so a before/after tuple list and tie explanation is the smallest clear representation.",
      text_alternative: "The complete sorted sequence and reason are provided as text.",
    },
    terms: [
      {
        term: "sort key",
        first_learner_visible_use: "ordering exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The code and following sentence define keys as the ORDER BY expressions applied from left to right.",
      },
      {
        term: "tie",
        first_learner_visible_use: "ordering exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is defined in context as rows sharing the same value for the current sort key.",
      },
    ],
  }),

  lesson({
    id: "postgresql-distinct",
    title: "Duplicate Removal Without Ordering Assumptions",
    summary: "Use `DISTINCT` to collapse duplicate result rows while adding `ORDER BY` separately when order must be guaranteed.",
    kpTitle: "DISTINCT changes result membership but does not guarantee result order",
    exposition: lines(
      "`SELECT DISTINCT ...` removes duplicate rows from the selected result columns. Duplicate status is evaluated on the output shape: two source rows can differ in omitted columns yet collapse if all selected values match.",
      "",
      "`DISTINCT` does **not** guarantee sorting. Some implementations or old versions may happen to emit an ordered-looking result, but the SQL standard and current PostgreSQL do not promise that effect. State both intentions when both matter:",
      "",
      "```sql",
      "SELECT DISTINCT city",
      "FROM readings",
      "ORDER BY city;",
      "```"
    ),
    examples: [
      lines(
        "Rows have cities `Pine`, `Ash`, `Pine`. `SELECT DISTINCT city FROM visits;` returns one Pine row and one Ash row, but either may display first. Adding `ORDER BY city` guarantees Ash then Pine."
      ),
      lines(
        "Rows `(red, S)`, `(red, M)`, `(blue, S)` remain three distinct rows under `SELECT DISTINCT color, size`. Under `SELECT DISTINCT color`, the two red source rows collapse because size is no longer part of the output comparison."
      ),
    ],
    problems: [
      multipleChoice(
        "projected-duplicates",
        "Source rows are `(Ada, north)`, `(Ada, south)`, and `(Bo, north)`. What values can `SELECT DISTINCT name` return?",
        ["Ada, Ada, Bo", "Ada and Bo, in no guaranteed order", "north and south", "Ada only"],
        1,
        "The selected output contains names only, so the two Ada values collapse; DISTINCT supplies no ordering guarantee."
      ),
      written(
        "construct-both",
        "Write a query that returns each distinct `category` from `products` exactly once and guarantees alphabetical category order.",
        "The answer must combine `SELECT DISTINCT category FROM products` with `ORDER BY category`. Equivalent formatting is acceptable.",
        "`SELECT DISTINCT category FROM products ORDER BY category;`"
      ),
      multipleChoice(
        "two-column-identity",
        "Rows are `(A, 1)`, `(A, 2)`, `(A, 1)`. How many rows remain under `SELECT DISTINCT code, version`?",
        ["1", "2", "3", "0"],
        1,
        "The duplicate pair (A,1) collapses, while (A,2) is a distinct two-column output row."
      ),
      written(
        "diagnose-order",
        "A report uses `SELECT DISTINCT region FROM offices;` and claims the regions are guaranteed alphabetically sorted because duplicates were removed. Diagnose the conflation and repair the query.",
        "The response must distinguish membership/deduplication from ordering and add `ORDER BY region`. It must not claim DISTINCT guarantees a sort.",
        "DISTINCT controls which duplicate result rows remain, not their order. Use `SELECT DISTINCT region FROM offices ORDER BY region;`."
      ),
      written(
        "review-output-shape",
        "During delayed review, rows are `(tea, hot)`, `(tea, iced)`, `(coffee, hot)`, and `(tea, hot)`. List the distinct rows for output columns `(drink, style)` and explain which source row collapses.",
        "The answer must retain `(tea, hot)`, `(tea, iced)`, and `(coffee, hot)` once each, with any order accepted, and identify the repeated `(tea, hot)` pair as the duplicate.",
        "The distinct pairs are (tea, hot), (tea, iced), and (coffee, hot), in any order. The second occurrence of the identical (tea, hot) output pair collapses."
        ,true
      ),
      multipleChoice(
        "review-old-behavior",
        "During delayed review, an older system happened to sort rows while computing DISTINCT. What should a current PostgreSQL query do when sorted output is required?",
        ["Rely on the old observation", "Add an explicit ORDER BY", "Replace DISTINCT with INSERT", "Remove the select list"],
        1,
        "Sorting is not required as a side effect of DISTINCT, so ORDER BY must express the current output-order requirement.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-ordering"],
    tags: ["postgresql", "sql", "distinct"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.5 Querying a Table, DISTINCT paragraphs and footnote 3",
        source_atom: "`DISTINCT` removes duplicate result rows but does not guarantee their order; `ORDER BY` must be used separately for consistent ordering.",
        learner_action: "Compute distinct rows from a fresh projected result and repair an unsupported ordering assumption.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.5 Querying a Table, DISTINCT example",
      relationship: "Projection determines the compared row shape, DISTINCT collapses identical shapes, and ORDER BY separately arranges survivors.",
      meaningful_visual: false,
      representation: "Before/after tuple lists plus an explicit two-clause SQL block",
      learner_action: "Compare only selected fields, collapse exact duplicates, then apply ordering only if stated.",
      reason: "The operation is a small exact set transformation whose values are clearer in literal tuples than pictorial marks.",
      text_alternative: "The input and survivor tuples are all written out.",
    },
    terms: [
      {
        term: "DISTINCT",
        first_learner_visible_use: "DISTINCT exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as removing duplicate rows from the selected result columns.",
      },
    ],
  }),

  lesson({
    id: "postgresql-inner-join",
    title: "Matching Rows Across Tables",
    summary: "Apply a join condition to produce exactly the cross-table row pairs whose values match.",
    kpTitle: "An inner join emits only row pairs that make its ON condition true",
    exposition: lines(
      "A **join query** accesses two tables (or two instances of one table) and combines row pairs. In an inner join, the `ON` expression decides which left/right pairs survive:",
      "",
      "```sql",
      "SELECT orders.order_id, customers.name",
      "FROM orders JOIN customers",
      "  ON orders.customer_id = customers.customer_id;",
      "```",
      "",
      "Conceptually, compare candidate pairs and keep those making the condition true. An unmatched row on either side contributes no result row to this inner join. PostgreSQL can execute the query more efficiently than literally checking every pair; the pairwise model explains results, not the implementation strategy.",
      "",
      "The older `FROM orders, customers WHERE orders.customer_id = customers.customer_id` spelling produces the same pairs. Explicit `JOIN ... ON` separates the pairing condition from later row filters and is easier to read."
    ),
    examples: [
      lines(
        "`orders` contains `(O1, C2)`, `(O2, C1)`, `(O3, C9)`; `customers` contains `(C1, Ivo)` and `(C2, Bea)`. Joining on equal customer IDs yields `(O1, Bea)` and `(O2, Ivo)`. O3 disappears because no customer row has C9."
      ),
      lines(
        "Table `measurements` has site codes X and Y; table `sites` has codes Y and Z. An inner join on equal code yields only the Y pair. X is unmatched on the left and Z unmatched on the right, so neither appears."
      ),
    ],
    problems: [
      written(
        "compute-pairs",
        "Table `loans` has `(L1, M2)`, `(L2, M1)`, `(L3, M2)` for `(loan_id, member_id)`. Table `members` has `(M1, Noor)` and `(M2, Eli)`. List the `(loan_id, member_name)` rows from an inner join on equal member_id.",
        "The answer must produce `(L1, Eli)`, `(L2, Noor)`, and `(L3, Eli)` exactly once each. Any output order is acceptable because no sort was requested.",
        "(L1, Eli), (L2, Noor), and (L3, Eli), in any order."
      ),
      multipleChoice(
        "unmatched-left",
        "`events` contains organizer IDs A and B; `organizers` contains only A. Under an inner join on organizer ID, what happens to the B event?",
        ["It appears with invented organizer A", "It is omitted because no pair satisfies the join condition", "It appears twice", "It deletes the B source row"],
        1,
        "An inner join emits only matching pairs; omission from the result does not mutate the unmatched source row."
      ),
      written(
        "construct-join",
        "Write an explicit join query returning `shipments.shipment_id` and `carriers.name` by matching `shipments.carrier_code` to `carriers.code`.",
        "The answer must use both tables, an explicit JOIN/ON equality between the supplied columns, and select the requested qualified outputs. Either table may appear first if the equality and output meaning are preserved.",
        "`SELECT shipments.shipment_id, carriers.name FROM shipments JOIN carriers ON shipments.carrier_code = carriers.code;`"
      ),
      multipleChoice(
        "missing-condition",
        "Which clause states how a row from `a` is paired with a row from `b` in `FROM a JOIN b ON a.key = b.key`?",
        ["`SELECT`", "`FROM` alone", "`ON a.key = b.key`", "The semicolon"],
        2,
        "The ON expression supplies the truth condition that a candidate row pair must satisfy."
      ),
      written(
        "review-many-matches",
        "During delayed review, `authors` contains `(A1, Uma)` and `books` contains `(B1, A1)`, `(B2, A1)`, `(B3, A9)`. List the `(author_name, book_id)` inner-join result on author ID and explain the multiplicity.",
        "The answer must include `(Uma, B1)` and `(Uma, B2)`, omit B3, and explain that the one A1 author row matches two separate book rows.",
        "(Uma, B1) and (Uma, B2). The A1 author pairs with both A1 book rows; B3 has author ID A9 and has no matching author."
        ,true
      ),
      multipleChoice(
        "review-explicit-equivalence",
        "During delayed review, which older-style query has the same pairing rule as `FROM p JOIN q ON p.code = q.code`?",
        ["`FROM p, q WHERE p.code = q.code`", "`FROM p ORDER BY q.code`", "`FROM p DISTINCT q`", "`FROM p DELETE q`"],
        0,
        "The comma table list plus the same equality in WHERE is the older implicit join syntax described as result-equivalent.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-select-list"],
    tags: ["postgresql", "sql", "join", "inner-join"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.6 Joins Between Tables, paragraphs 1-2 and 7-8",
        source_atom: "A join combines rows from two table instances according to a pairing expression; an inner join omits unmatched rows, and explicit JOIN/ON is result-equivalent to the older comma/WHERE syntax while making the condition clearer.",
        learner_action: "Compute the matching row pairs for a fresh two-table data set or construct the corresponding explicit join.",
      },
      {
        source_anchor: "PostgreSQL 18 §2.6 footnote 4",
        source_atom: "Pairwise comparison is a conceptual result model rather than a claim about PostgreSQL's physical join algorithm.",
        learner_action: "Distinguish a semantic pairing trace from an implementation claim.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.6 inner-join example",
      relationship: "Rows from two tables form candidate pairs, and equality retains only matching connectors.",
      meaningful_visual: true,
      representation: "postgresql-inner-join-pairing-map attached to the first worked example",
      learner_action: "Follow each customer-ID connector and enumerate only connected order/customer pairs.",
      text_alternative: "The worked example lists every source row, both matches, and the unmatched row in prose.",
    },
    terms: [
      {
        term: "join query",
        first_learner_visible_use: "inner-join exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines a join query as combining row pairs from two table instances.",
      },
      {
        term: "inner join",
        first_learner_visible_use: "inner-join exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The exposition defines it by retaining only pairs whose ON condition is true and omitting unmatched rows.",
      },
    ],
  }),

  lesson({
    id: "postgresql-join-qualification",
    title: "Unambiguous Join Columns",
    summary: "Qualify join columns and select only the fields needed so duplicate names cannot change or obscure a query's meaning.",
    kpTitle: "A table-qualified column name identifies one source in a multi-table query",
    exposition: lines(
      "A join result conceptually concatenates the columns of each matching left/right row. `SELECT *` can therefore return redundant fields, such as both versions of a matching city name.",
      "",
      "If two joined tables contain the same column name, an unqualified reference can be ambiguous. Prefix the column with its table or table alias:",
      "",
      "```sql",
      "SELECT packages.code, hubs.location",
      "FROM packages JOIN hubs",
      "  ON packages.hub_code = hubs.code;",
      "```",
      "",
      "Qualifying all columns in a join is useful even before a collision exists: a later added duplicate name will not make the existing reference ambiguous. Explicit output columns also prevent redundant join keys from leaking into the result."
    ),
    examples: [
      lines(
        "Both `staff` and `teams` have a column named `name`. `SELECT name FROM staff JOIN teams ON staff.team_id = teams.team_id;` does not identify which name is requested. `SELECT staff.name AS employee, teams.name AS team ...` makes both sources and output meanings explicit."
      ),
      lines(
        "Tables `readings(site, value)` and `sites(site, region)` join on site. `SELECT readings.site, readings.value, sites.region` returns the site key once rather than returning both source `site` columns through `*`."
      ),
    ],
    problems: [
      multipleChoice(
        "resolve-name",
        "Tables `players` and `clubs` both contain `name`. Which expression unambiguously requests the player's name?",
        ["`name`", "`players.name`", "`clubs`", "`name.players`"],
        1,
        "The table prefix `players.` identifies the intended source column."
      ),
      written(
        "construct-qualified",
        "Tables `orders(order_id, store_id)` and `stores(store_id, city)` are joined on store_id. Write the select list and FROM/JOIN clauses that return only `orders.order_id` and `stores.city`, with every referenced column qualified.",
        "The answer must select the two requested qualified columns and join `orders.store_id = stores.store_id`. Either table order is acceptable if the result meaning is unchanged.",
        "`SELECT orders.order_id, stores.city FROM orders JOIN stores ON orders.store_id = stores.store_id;`"
      ),
      multipleChoice(
        "avoid-duplicate-output",
        "A join matches `visits.patient_id` to `patients.patient_id`. The result should contain one patient ID, visit date, and patient name. Which select list has that shape?",
        ["`SELECT *`", "`SELECT visits.patient_id, visits.visit_date, patients.name`", "`SELECT patient_id, patient_id`", "`SELECT visits, patients`"],
        1,
        "The explicit list returns one qualified key plus the two requested fields without concatenating every source column."
      ),
      written(
        "future-collision",
        "A join currently uses unqualified `status`, and only table `tickets` has that column. Explain how adding a `status` column to joined table `queues` can break the query, then give the resilient reference for ticket status.",
        "The answer must identify the later ambiguity and give `tickets.status` (or a defined ticket-table alias) as the resilient reference.",
        "After queues gains status, the bare name no longer identifies one table. Use `tickets.status` so the reference remains tied to the ticket column."
      ),
      written(
        "review-aliases",
        "During delayed review, query aliases are `invoices i` and `clients c`. Write an unambiguous ON condition matching `i.client_no` to `c.client_no` and a select list returning invoice number plus client name.",
        "The answer must use alias-qualified columns: `ON i.client_no = c.client_no` and select `i.invoice_no, c.name`. A complete valid query or the requested fragments are accepted.",
        "`SELECT i.invoice_no, c.name FROM invoices i JOIN clients c ON i.client_no = c.client_no;`"
        ,true
      ),
      multipleChoice(
        "review-source",
        "During delayed review, aliases are `r` for `routes` and `s` for `stops`, and both have `code`. Which reference specifically names the stop code?",
        ["`code`", "`routes.code`", "`s.code`", "`code.s`"],
        2,
        "The alias prefix `s.` names the stops table instance and disambiguates its code column.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-inner-join"],
    tags: ["postgresql", "sql", "join", "qualification"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.6 Joins Between Tables, result observations and qualified query",
        source_atom: "A joined row concatenates source columns, explicit select lists avoid redundant outputs, and table-qualified names disambiguate collisions and protect against later added duplicate names.",
        learner_action: "Repair or construct a join so every requested field has one unambiguous source and result position.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.6 qualified-column example",
      relationship: "Each qualified reference selects one named field from one of two joined table instances.",
      meaningful_visual: false,
      representation: "A formatted SQL block whose prefixes repeat the source-table names",
      learner_action: "Trace each prefix to its table in FROM/JOIN and compare the explicit result schema.",
      reason: "The exact identifier prefixes are the evidence, and code keeps them adjacent to the corresponding source declaration.",
      text_alternative: "The prose names every source/output mapping.",
    },
    terms: [
      {
        term: "qualified column name",
        first_learner_visible_use: "join-qualification exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is defined by prefixing a column with its table or alias, with a complete query example.",
      },
      {
        term: "table alias",
        first_learner_visible_use: "join-qualification exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is introduced as a shorter name used as the qualifier; delayed-review prompts explicitly supply alias-to-table mappings.",
      },
    ],
  }),

  lesson({
    id: "postgresql-outer-join",
    title: "Preserving Unmatched Rows",
    summary: "Choose a left, right, or full outer join according to which side's unmatched rows the result must retain.",
    kpTitle: "An outer join preserves specified unmatched rows using nulls for the missing side",
    exposition: lines(
      "An inner join drops every unmatched row. An **outer join** can preserve it by emitting the available side and substituting null values for columns from the missing side.",
      "",
      "| Join form | Minimum preservation guarantee |",
      "| --- | --- |",
      "| `LEFT OUTER JOIN` | every left-table row appears at least once |",
      "| `RIGHT OUTER JOIN` | every right-table row appears at least once |",
      "| `FULL OUTER JOIN` | every row from both sides appears at least once |",
      "",
      "Matched rows still combine normally. ‘Left’ and ‘right’ refer to table position around the join operator, not to which table is more important in the application."
    ),
    examples: [
      lines(
        "`requests` (left) contains IDs R1 and R2; `responses` (right) contains only R1. A left outer join on request ID returns the matched R1 pair plus R2 with null response fields. This makes the missing response visible without inventing one."
      ),
      lines(
        "`employees` has E1 and `badges` has E1 and orphan badge E9. A full outer join on employee ID returns the E1 match and the unmatched E9 badge with null employee fields. A left join from employees would omit E9."
      ),
    ],
    problems: [
      multipleChoice(
        "choose-left",
        "A report must list every `projects` row even when no matching `owners` row exists. `projects` appears before the join operator. Which form states that guarantee?",
        ["`projects INNER JOIN owners`", "`projects LEFT OUTER JOIN owners`", "`projects RIGHT OUTER JOIN owners`", "`projects CROSS DELETE owners`"],
        1,
        "A left outer join preserves every row from the table on the left, projects."
      ),
      written(
        "compute-left",
        "Left table `devices` has D1 and D2. Right table `repairs` has `(D2, R7)`. List `(device_id, repair_id)` from a left outer join on device ID, using `null` for a missing repair.",
        "The answer must include `(D1, null)` and `(D2, R7)` exactly once each. Any order is acceptable absent ORDER BY.",
        "(D1, null) and (D2, R7), in any order."
      ),
      multipleChoice(
        "choose-full",
        "Table A has an unmatched row A9 and table B has an unmatched row B8. A reconciliation must expose unmatched rows from both tables. Which join is required?",
        ["Inner join", "Left outer join from A", "Right outer join from A", "Full outer join"],
        3,
        "Only a full outer join guarantees preservation of unmatched rows from both sides in one result."
      ),
      written(
        "diagnose-null",
        "A left join result shows `(shipment S4, carrier_name null)`. Explain what this result establishes about the join and what it does not establish about all source data.",
        "The answer must infer that S4 was preserved from the left with no right row matching the ON condition. It must not claim every carrier column in the source table is null or that the shipment row was deleted.",
        "S4 is a left-table shipment for which no carrier row satisfied the join condition, so the missing right-side name is represented by null. This says nothing about carrier names in unrelated source rows and does not remove S4."
      ),
      multipleChoice(
        "review-right",
        "During delayed review, `orders` is left and `regions` is right. A report must include every region even when it has no order. Which form directly preserves the right side?",
        ["`orders RIGHT OUTER JOIN regions`", "`orders INNER JOIN regions`", "`orders LEFT OUTER JOIN regions`", "`orders DISTINCT regions`"],
        0,
        "With regions on the right, RIGHT OUTER JOIN preserves every region row.",
        true
      ),
      written(
        "review-full-result",
        "During delayed review, left table has keys 1 and 2; right table has keys 2 and 3. For a full outer join on equal key, list the key pairings using null for the absent side.",
        "The answer must give `(1, null)`, `(2, 2)`, and `(null, 3)` with the left key first and right key second. Any output order is acceptable.",
        "(1, null), (2, 2), and (null, 3), in any order."
        ,true
      ),
    ],
    keyPrerequisites: ["postgresql-inner-join"],
    tags: ["postgresql", "sql", "join", "outer-join"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.6 Joins Between Tables, outer-join paragraphs and exercise",
        source_atom: "A left outer join preserves every left row and substitutes nulls for a missing right match; the exercise requires inferring the analogous right and full outer-join preservation rules.",
        learner_action: "Select an outer-join direction from a preservation requirement and compute fresh matched and unmatched output rows.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.6 outer-join example and exercise",
      relationship: "Inner matches connect normally while preservation rules route unmatched rows to outputs with null placeholders.",
      meaningful_visual: true,
      representation: "postgresql-outer-join-preservation-map attached to the first worked example",
      learner_action: "Trace each unmatched row through the left, right, and full preservation lanes.",
      text_alternative: "The table of join guarantees and worked output tuples state the same preservation rules.",
    },
    terms: [
      {
        term: "outer join",
        first_learner_visible_use: "outer-join exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as preserving unmatched rows with nulls for the missing side; the following table distinguishes directions.",
      },
      {
        term: "null",
        first_learner_visible_use: "outer-join exposition, sentence 2",
        classification: "covered-by-prerequisite",
        definition_or_prerequisite: "postgresql-bulk-copy-core defines null as unknown/absent; here it specifically marks columns from a missing join side.",
      },
    ],
  }),

  lesson({
    id: "postgresql-self-join",
    title: "Comparing Rows Within One Table",
    summary: "Use two aliases for one table so a join condition can compare distinct row instances without confusing their columns.",
    kpTitle: "A self join gives one table two distinguishable row roles",
    exposition: lines(
      "A **self join** joins a table to another instance of itself. Because both instances expose the same column names, each must receive a distinct alias such as `a` and `b`.",
      "",
      "```sql",
      "SELECT a.name, b.name",
      "FROM ranges a JOIN ranges b",
      "  ON a.low < b.low AND a.high > b.high;",
      "```",
      "",
      "Here `a` plays the containing-range role and `b` the contained-range role. The aliases do not copy or mutate the table; they let one query refer to two candidate rows and assign each reference a role. Aliases can also shorten ordinary multi-table joins."
    ),
    examples: [
      lines(
        "Rows are `(Wide, 0, 20)`, `(Mid, 5, 15)`, and `(High, 12, 25)`. Under `a.low < b.low AND a.high > b.high`, pair `(Wide, Mid)` survives because 0 < 5 and 20 > 15. `(Mid, Wide)` fails both role-oriented comparisons."
      ),
      lines(
        "An employees table has `(E1, manager null)`, `(E2, manager E1)`, and `(E3, manager E1)`. With aliases `worker` and `boss`, matching `worker.manager = boss.id` yields E2→E1 and E3→E1 while keeping the two roles readable."
      ),
    ],
    problems: [
      written(
        "compute-pairs",
        "Table `intervals` has `(A, 0, 10)`, `(B, 2, 8)`, `(C, 5, 12)` for `(label, low, high)`. List alias-role pairs `(outer.label, inner.label)` satisfying `outer.low < inner.low AND outer.high > inner.high`.",
        "The answer must give `(A, B)` only. It must evaluate both strict comparisons and preserve the outer/inner role order.",
        "(A, B) only: 0 < 2 and 10 > 8. A does not contain C because 10 is not above 12; B contains neither other interval."
      ),
      multipleChoice(
        "need-alias",
        "Why does a self join use aliases such as `child` and `parent`?",
        ["To create two permanent copies of the table", "To distinguish the two row roles and their same-named columns", "To sort every row automatically", "To remove unmatched rows from storage"],
        1,
        "Aliases let the query distinguish references to two instances/roles of the same table without copying data."
      ),
      written(
        "construct-manager",
        "Table `staff` has columns `id`, `name`, and `manager_id`. Write a self join returning worker name and manager name by matching `worker.manager_id` to `manager.id`.",
        "The answer must name two aliases for staff, select one name from each role, and use the supplied manager-to-id equality. Equivalent alias names are accepted if roles are unambiguous.",
        "`SELECT worker.name, manager.name FROM staff worker JOIN staff manager ON worker.manager_id = manager.id;`"
      ),
      multipleChoice(
        "role-reversal",
        "For the containing-range condition `a.low < b.low AND a.high > b.high`, what does swapping output aliases from `(a,b)` to `(b,a)` do?",
        ["It reports the contained row first instead of the containing row", "It changes every low value", "It turns the query into an outer join", "It deletes the aliases"],
        0,
        "The ON condition still assigns a as containing and b as contained; reversing the select-list order changes how those roles are displayed."
      ),
      multipleChoice(
        "review-pair-direction",
        "During delayed review, rows are `(X, 1, 9)` and `(Y, 3, 7)`. Which ordered alias pair satisfies `larger.low < smaller.low AND larger.high > smaller.high`?",
        ["(Y, X)", "(X, Y)", "Both directions", "Neither direction"],
        1,
        "X's bounds strictly contain Y's, so X must occupy the larger alias and Y the smaller alias.",
        true
      ),
      written(
        "review-peer-compare",
        "During delayed review, table `prices` has `(P1, 8)`, `(P2, 11)`, `(P3, 8)`. Using roles `left_item` and `right_item`, list ordered pairs of different IDs with equal price where `left_item.id < right_item.id`.",
        "The answer must give `(P1, P3)` only: equal price plus the supplied ID-order condition removes the reverse duplicate and self-pairs.",
        "(P1, P3) only. P1 and P3 both cost 8, and P1's ID is less than P3's; P2 has no equal-price partner."
        ,true
      ),
    ],
    keyPrerequisites: ["postgresql-inner-join", "postgresql-join-qualification"],
    tags: ["postgresql", "sql", "join", "self-join"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.6 Joins Between Tables, self-join paragraphs",
        source_atom: "A self join compares multiple rows from one table by assigning distinct aliases to its table instances; aliases disambiguate roles and can abbreviate other joins.",
        learner_action: "Trace or construct a self join whose aliases preserve the direction of a fresh row-to-row comparison.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.6 self-join example",
      relationship: "Two aliases assign distinct semantic roles to candidate rows from one shared table.",
      meaningful_visual: false,
      representation: "Role-labeled tuples and a language-tagged self-join block",
      learner_action: "Evaluate each comparison with one row fixed in each named role.",
      reason: "The decisive evidence is directional inequality on compact tuples; role labels beside literal expressions avoid the visual clutter of all pairwise arrows.",
      text_alternative: "The examples enumerate surviving and reversed pairs in prose.",
    },
    terms: [
      {
        term: "self join",
        first_learner_visible_use: "self-join exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "It is defined as joining a table to another instance of itself, with aliases assigning roles.",
      },
    ],
  }),

  lesson({
    id: "postgresql-aggregate-reduction",
    title: "Reducing Many Rows to One Result",
    summary: "Choose and calculate an aggregate that produces the requested single result from a supplied set of rows.",
    kpTitle: "An aggregate function computes one value from multiple input rows",
    exposition: lines(
      "An **aggregate function** combines values from multiple input rows into one result. The tutorial introduces:",
      "",
      "| Function | Result over the input rows |",
      "| --- | --- |",
      "| `count` | number of input rows or values counted |",
      "| `sum` | total |",
      "| `avg` | arithmetic average |",
      "| `max` | greatest value |",
      "| `min` | least value |",
      "",
      "`SELECT max(score) FROM attempts;` returns one maximum value for the whole selected input set. It does not identify the row that supplied the value; finding that row is a separate operation."
    ),
    examples: [
      lines(
        "Table `depths` supplies values 4, 11, 7, and 11. `max(depth)` is 11, `min(depth)` is 4, `sum(depth)` is 33, `avg(depth)` is 8.25, and `count(*)` is 4. Each aggregate produces one result over the four input rows."
      ),
      lines(
        "Scores are `(Kai, 82)`, `(Mara, 94)`, and `(Niko, 88)`. `SELECT max(score)` yields 94 but not the name Mara. The aggregate reduced the score values; the employee row was not part of the selected aggregate result."
      ),
    ],
    problems: [
      multipleChoice(
        "choose-function",
        "Readings are 7, 3, 9, and 4. Which aggregate result answers ‘What is the least reading?’",
        ["`count = 4`", "`max = 9`", "`min = 3`", "`sum = 23`"],
        2,
        "The requested least value is the minimum, which is 3 for the supplied readings."
      ),
      written(
        "calculate-average",
        "A table supplies durations 6, 10, 8, and 12 minutes. Calculate the result of `avg(duration)` and show the arithmetic.",
        "The response must total the four values to 36, divide by 4, and report an average of 9 minutes. Equivalent arithmetic notation is accepted.",
        "`(6 + 10 + 8 + 12) / 4 = 36 / 4 = 9`, so avg(duration) is 9 minutes."
      ),
      written(
        "construct-query",
        "Write a query returning the greatest `elevation` value from table `peaks` as one aggregate result.",
        "The answer must select `max(elevation)` from peaks. An optional result alias and harmless formatting are acceptable.",
        "`SELECT max(elevation) FROM peaks;`"
      ),
      multipleChoice(
        "row-identity-boundary",
        "Rows are `(Rae, 15)`, `(Sol, 20)`, `(Uma, 20)`. What does `SELECT max(points) FROM scores;` return by itself?",
        ["Rae", "Sol only", "Uma only", "The single value 20, without choosing a name"],
        3,
        "The aggregate operates on points and returns the maximum value; it does not select either tied source name."
      ),
      written(
        "review-multiple-results",
        "During delayed review, values are 2, 5, and 8. Calculate `count(*)`, `sum(value)`, and `avg(value)` as three separate aggregate outputs.",
        "The answer must give count 3, sum 15, and average 5. It must not confuse row count with total value.",
        "count(*) = 3, sum(value) = 15, and avg(value) = 15 / 3 = 5."
        ,true
      ),
      multipleChoice(
        "review-minmax",
        "During delayed review, temperatures are -3, 0, 7, and -1. Which pair is `(min, max)`?",
        ["(-3, 7)", "(7, -3)", "(-1, 0)", "(4, 3)"],
        0,
        "The least supplied temperature is -3 and the greatest is 7.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-select-list"],
    tags: ["postgresql", "sql", "aggregate"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.7 Aggregate Functions, opening paragraphs",
        source_atom: "Aggregate functions compute one result from multiple input rows; the tutorial introduces count, sum, avg, max, and min.",
        learner_action: "Select and calculate the aggregate that answers a fresh quantitative question, while distinguishing a value result from row identity.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.7 Aggregate Functions, opening paragraphs",
      relationship: "Several input values reduce to one result according to the selected operation.",
      meaningful_visual: false,
      representation: "A Markdown function/result table and explicit arithmetic reductions",
      learner_action: "Apply the chosen reduction to every supplied input value.",
      reason: "The finite mapping and short calculations are clearer as a table and arithmetic than as a decorative funnel diagram.",
      text_alternative: "The table and calculations are the primary accessible representation.",
    },
    terms: [
      {
        term: "aggregate function",
        first_learner_visible_use: "aggregate-reduction exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as combining multiple input-row values into one result; the table names five instances.",
      },
    ],
  }),

  lesson({
    id: "postgresql-grouped-aggregates",
    title: "One Aggregate Result per Group",
    summary: "Partition rows by `GROUP BY` values and calculate each aggregate independently inside its group.",
    kpTitle: "GROUP BY creates one aggregate context for each distinct key",
    exposition: lines(
      "Without grouping, an aggregate uses one input set. `GROUP BY` partitions the input rows by equal key values and produces one aggregate result row per group.",
      "",
      "```sql",
      "SELECT category, count(*), max(price)",
      "FROM products",
      "GROUP BY category;",
      "```",
      "",
      "Every distinct category has its own count and maximum computed only from rows in that category. A group key belongs in the result because it identifies which input partition the aggregate values describe."
    ),
    examples: [
      lines(
        "Rows are `(red, 3)`, `(blue, 8)`, `(red, 5)`, `(blue, 2)`, and `(green, 4)`. Grouping by color gives red: count 2, max 5; blue: count 2, max 8; green: count 1, max 4. The result has three rows—one per distinct color."
      ),
      lines(
        "Sales `(west, 10)`, `(west, 7)`, `(east, 4)` grouped by region yield west sum 17 and east sum 4. Computing one total of 21 would answer a different ungrouped question."
      ),
    ],
    problems: [
      written(
        "calculate-groups",
        "Rows `(A, 2)`, `(B, 5)`, `(A, 7)`, `(B, 1)`, `(A, 3)` represent `(team, points)`. Calculate `count(*)` and `max(points)` for each team after `GROUP BY team`.",
        "The answer must give A: count 3, max 7 and B: count 2, max 5. Either group order is acceptable.",
        "Team A has count 3 and max 7. Team B has count 2 and max 5."
      ),
      written(
        "construct-query",
        "Write a query returning each `department` and the average `salary` for that department from table `employees`.",
        "The answer must select department and `avg(salary)` from employees and group by department. An optional aggregate alias is accepted.",
        "`SELECT department, avg(salary) FROM employees GROUP BY department;`"
      ),
      multipleChoice(
        "result-row-count",
        "Rows contain region values north, south, north, west, and south. How many result rows does `SELECT region, count(*) ... GROUP BY region` produce?",
        ["2", "3", "5", "1"],
        1,
        "There are three distinct grouping keys—north, south, and west—so there are three aggregate result rows."
      ),
      written(
        "diagnose-global",
        "A request asks for total hours per project, but a query returns only `sum(hours)` over all rows. Diagnose the missing operation and give the result columns and clause needed.",
        "The answer must identify missing grouping, request project plus sum(hours) in the result, and use `GROUP BY project`.",
        "The query computes one global total rather than one per project. Use `SELECT project, sum(hours) FROM work_log GROUP BY project;`."
      ),
      multipleChoice(
        "review-group-membership",
        "During delayed review, values `(x, 4)`, `(y, 9)`, `(x, 6)` are grouped by the first field. What is `sum` for group x?",
        ["4", "6", "10", "19"],
        2,
        "Only the two x rows enter that group, producing 4 + 6 = 10.",
        true
      ),
      written(
        "review-two-keys",
        "During delayed review, rows are `(north, open, 2)`, `(north, closed, 5)`, `(north, open, 3)`, `(south, open, 7)`. Group by `region, status` and calculate `sum(value)` for every group.",
        "The answer must form three key pairs and totals: north/open 5, north/closed 5, south/open 7. Any group order is accepted.",
        "(north, open) sums to 5; (north, closed) sums to 5; (south, open) sums to 7."
        ,true
      ),
    ],
    keyPrerequisites: ["postgresql-aggregate-reduction"],
    tags: ["postgresql", "sql", "group-by", "aggregate"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.7 Aggregate Functions, GROUP BY example",
        source_atom: "`GROUP BY` forms one input group per distinct key and computes aggregate outputs independently for each group.",
        learner_action: "Partition a fresh row set by one or more keys and compute each group's aggregate result.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.7 GROUP BY example",
      relationship: "Equal key values partition source rows into distinct aggregate input sets.",
      meaningful_visual: false,
      representation: "Grouped tuple lists and a group-key/result table",
      learner_action: "Sort supplied rows into key buckets before reducing values inside each bucket.",
      reason: "A small table makes exact group membership and computed values simultaneously inspectable without an additional visual asset.",
      text_alternative: "The group membership and results are written explicitly.",
    },
    terms: [
      {
        term: "GROUP BY",
        first_learner_visible_use: "grouped-aggregate exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as partitioning rows by equal key values, followed by a complete query and computed example.",
      },
      {
        term: "group key",
        first_learner_visible_use: "grouped-aggregate exposition, final sentence",
        classification: "defined-locally",
        definition_or_prerequisite: "It is the value or values named by GROUP BY that identify an input partition.",
      },
    ],
  }),

  lesson({
    id: "postgresql-aggregate-filter-stages",
    title: "Filtering Before or After Aggregation",
    summary: "Place a condition in `WHERE` or `HAVING` according to whether it filters input rows or completed groups.",
    kpTitle: "WHERE filters aggregate inputs while HAVING filters aggregate results",
    exposition: lines(
      "Aggregate queries have two different filter stages:",
      "",
      "1. `WHERE` evaluates source rows **before** grouping and aggregation. Rejected rows never enter any aggregate.",
      "2. `HAVING` evaluates group result rows **after** grouping and aggregation. It can use aggregate values such as `count(*)` or `max(score)`.",
      "",
      "An aggregate call cannot appear in the same query level's `WHERE`, because that input filter must run before the aggregate exists. A `HAVING` condition without an aggregate is allowed but is seldom useful when the same source-row restriction can be applied earlier and more efficiently in `WHERE`.",
      "",
      "```sql",
      "SELECT team, count(*)",
      "FROM attempts",
      "WHERE passed = 'yes'",
      "GROUP BY team",
      "HAVING count(*) >= 3;",
      "```",
      "",
      "This counts passed rows per team, then keeps teams whose resulting count is at least three."
    ),
    examples: [
      lines(
        "Rows are `(A, yes)`, `(A, no)`, `(A, yes)`, `(B, yes)`. `WHERE passed = 'yes'` removes A's no row before counting, producing A count 2 and B count 1. `HAVING count(*) >= 2` then retains only group A."
      ),
      lines(
        "A request says ‘show cities whose maximum temperature is below 30.’ The condition depends on a completed group maximum, so `HAVING max(temp) < 30` expresses it. `WHERE max(temp) < 30` is invalid at that query level because WHERE chooses the inputs before max is computed."
      ),
    ],
    problems: [
      multipleChoice(
        "choose-where",
        "A query should average only rows whose `valid` value is `'yes'`, then report the average per sensor. Where should `valid = 'yes'` be applied?",
        ["In WHERE before GROUP BY", "In HAVING after avg", "Inside ORDER BY only", "After the semicolon"],
        0,
        "Validity decides which source rows enter each average, so it belongs in the pre-aggregation WHERE stage."
      ),
      written(
        "construct-having",
        "Write a query returning each `category` and `count(*)` from `items`, but only for categories whose completed count is greater than 4.",
        "The answer must group by category and use `HAVING count(*) > 4`. It must not place the aggregate condition in WHERE.",
        "`SELECT category, count(*) FROM items GROUP BY category HAVING count(*) > 4;`"
      ),
      written(
        "trace-two-stages",
        "Rows `(east, 4, yes)`, `(east, 9, no)`, `(west, 7, yes)`, `(west, 8, yes)` represent `(region, value, include)`. Apply `WHERE include = 'yes'`, group by region, then `HAVING max(value) >= 8`. State the surviving group result.",
        "The answer must remove east's value 9 before aggregation, compute east max 4 and west max 8, then retain west only with max 8.",
        "WHERE leaves east value 4 and west values 7 and 8. Their maxima are 4 and 8; HAVING keeps only `(west, 8)`."
      ),
      multipleChoice(
        "invalid-where-aggregate",
        "Why is `WHERE max(score) > 90` invalid at the same query level that computes `max(score)`?",
        ["WHERE runs after ORDER BY", "WHERE must choose input rows before the maximum is computed", "max can only process text", "HAVING deletes source rows"],
        1,
        "The input-filter stage precedes aggregate computation, so that same-level aggregate value does not yet exist for WHERE."
      ),
      written(
        "review-efficiency",
        "During delayed review, a grouped query needs only source rows with `region = 'north'`; the condition uses no aggregate. Choose WHERE or HAVING and justify the earlier-stage choice.",
        "The answer must choose WHERE, explain that region is a source-row property, and note that early rejection avoids grouping and aggregating irrelevant rows."
        ,"Use `WHERE region = 'north'`. It filters source rows before groups are formed, so south rows do not consume grouping or aggregate work.",
        true
      ),
      multipleChoice(
        "review-group-condition",
        "During delayed review, which clause correctly keeps only departments whose average salary exceeds 5000 after grouping by department?",
        ["`WHERE avg(salary) > 5000`", "`HAVING avg(salary) > 5000`", "`ORDER BY avg(salary) > 5000`", "`DISTINCT avg(salary) > 5000`"],
        1,
        "The condition depends on an aggregate result for each completed department group and therefore belongs in HAVING.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-grouped-aggregates", "postgresql-where-filter"],
    tags: ["postgresql", "sql", "where", "having", "aggregate"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.7 Aggregate Functions, HAVING and WHERE discussion",
        source_atom: "`WHERE` selects input rows before groups and aggregates, while `HAVING` selects group rows after aggregates; same-level aggregates cannot appear in WHERE, and nonaggregate conditions are normally more efficient in WHERE.",
        learner_action: "Place and trace a fresh condition at the correct aggregation stage, including the invalid same-level aggregate-in-WHERE boundary.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.7 WHERE/HAVING discussion",
      relationship: "Rows flow through WHERE, grouping, aggregate computation, and HAVING in a fixed logical sequence.",
      meaningful_visual: true,
      representation: "postgresql-aggregate-stage-map attached to the first worked example",
      learner_action: "Trace which rows are removed before groups form and which completed groups are removed afterward.",
      text_alternative: "The exposition provides the same ordered stages as a numbered list and the example lists every intermediate set.",
    },
    terms: [
      {
        term: "HAVING",
        first_learner_visible_use: "aggregate-filter exposition, numbered item 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The item defines it as the post-aggregation filter over group result rows and shows an aggregate condition.",
      },
    ],
  }),

  lesson({
    id: "postgresql-aggregate-subquery",
    title: "Locating Rows Behind an Aggregate",
    summary: "Use an independent aggregate subquery as a value that an outer row filter can compare against.",
    kpTitle: "A scalar aggregate subquery supplies a completed value to the outer WHERE",
    exposition: lines(
      "An aggregate such as `max(score)` returns a value but not the row or rows that produced it. Putting that aggregate directly in the same query's `WHERE` fails because WHERE runs first.",
      "",
      "A **subquery** is a query nested inside another query. It can compute its own aggregate independently; the outer query then compares each row with that completed value:",
      "",
      "```sql",
      "SELECT student",
      "FROM scores",
      "WHERE score = (SELECT max(score) FROM scores);",
      "```",
      "",
      "If several rows tie for the maximum, every tied row satisfies the outer equality and appears. The subquery must return a value shape compatible with the comparison used by the outer query."
    ),
    examples: [
      lines(
        "Rows are `(Pia, 14)`, `(Quin, 18)`, and `(Rui, 18)`. The inner query computes the single value 18. The outer WHERE tests each score against 18, so both Quin and Rui are returned; the pattern does not arbitrarily choose one tied row."
      ),
      lines(
        "Products have prices 5, 12, and 9. `WHERE price = (SELECT min(price) FROM products)` first obtains 5 from the inner query, then keeps the row priced 5. Replacing min with count would compare price to the row count, a different and usually unintended quantity."
      ),
    ],
    problems: [
      written(
        "construct-max-row",
        "Write a query returning every `item` from `inventory` whose `quantity` equals the maximum quantity in that table.",
        "The answer must compute `max(quantity)` in a nested SELECT and compare outer quantity to it. It must allow ties rather than using an unstated single-row choice.",
        "`SELECT item FROM inventory WHERE quantity = (SELECT max(quantity) FROM inventory);`"
      ),
      multipleChoice(
        "tie-result",
        "Scores are `(A, 9)`, `(B, 12)`, `(C, 12)`. What does an outer `WHERE score = (SELECT max(score) ...)` return?",
        ["A only", "B only", "C only", "B and C"],
        3,
        "The subquery yields 12, and both B and C satisfy the outer equality."
      ),
      written(
        "trace-min",
        "Rows `(north, 6)`, `(south, 2)`, `(east, 5)` represent `(site, delay)`. Trace a minimum-delay subquery and state which site row the outer equality retains.",
        "The answer must compute the inner minimum 2 and retain south because its delay equals that value.",
        "The inner `min(delay)` is 2. Comparing each outer row with 2 leaves the south row only."
      ),
      multipleChoice(
        "diagnose-direct",
        "Which query shape avoids the invalid same-level form `WHERE value = max(value)`?",
        ["`WHERE value = (SELECT max(value) FROM t)`", "`WHERE max = value FROM`", "`HAVING value WHERE max`", "`ORDER BY WHERE max(value)`"],
        0,
        "The nested SELECT computes its own aggregate before the outer WHERE comparison."
      ),
      written(
        "review-lowest-ties",
        "During delayed review, bids are `(M, 40)`, `(N, 35)`, `(O, 35)`, `(P, 50)`. State the result of a query selecting bidder where amount equals an independent `min(amount)` subquery, and explain ties.",
        "The answer must return N and O because the inner minimum is 35 and both outer rows equal it. Output order is unrestricted.",
        "The subquery returns 35, so bidders N and O both satisfy the outer equality and are returned."
        ,true
      ),
      multipleChoice(
        "review-shape",
        "During delayed review, an outer condition compares one numeric `cost` value with a nested query. Which nested result shape fits a scalar equality most directly?",
        ["One aggregate value such as `max(cost)`", "Three columns from every row", "A table name with no SELECT", "A DELETE statement"],
        0,
        "A single aggregate value has the scalar shape needed for one numeric equality comparison.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-aggregate-reduction", "postgresql-where-filter"],
    tags: ["postgresql", "sql", "subquery", "aggregate"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.7 Aggregate Functions, maximum-row subquery example",
        source_atom: "An aggregate cannot be used in the same-level WHERE, but an independent aggregate subquery can supply a value to the outer row comparison and preserve ties.",
        learner_action: "Construct or trace a nested aggregate query that locates all rows producing an extreme value.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.7 aggregate subquery example",
      relationship: "The inner query reduces rows to one value; the outer query compares every row with that value.",
      meaningful_visual: false,
      representation: "Nested, indented SQL plus a two-step inner-value/outer-row trace",
      learner_action: "Solve the inner SELECT first, then substitute its value into the outer comparison.",
      reason: "Indentation and explicit two-step evaluation expose the nesting more clearly than an additional flow graphic for this compact expression.",
      text_alternative: "The evaluation steps and all row comparisons are stated in prose.",
    },
    terms: [
      {
        term: "subquery",
        first_learner_visible_use: "aggregate-subquery exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is immediately defined as a query nested inside another query and instantiated by a full SQL block.",
      },
      {
        term: "scalar",
        first_learner_visible_use: "knowledge-point title",
        classification: "defined-locally",
        definition_or_prerequisite: "The exposition consistently calls the aggregate output one value; the final sentence describes compatible value shape, and problems contrast it with multirow/multicolumn results.",
      },
    ],
  }),

  lesson({
    id: "postgresql-aggregate-filter-option",
    title: "Per-Aggregate Input Filters",
    summary: "Use `FILTER` to restrict one aggregate's inputs without removing rows from neighboring aggregates in the same group.",
    kpTitle: "FILTER changes only the aggregate call to which it is attached",
    exposition: lines(
      "`FILTER (WHERE condition)` is attached to one aggregate call. It removes failing rows from **that aggregate's input only**; other aggregates in the same SELECT still see the rows allowed by the query's ordinary WHERE stage.",
      "",
      "```sql",
      "SELECT team,",
      "       count(*) FILTER (WHERE passed = 'yes') AS pass_count,",
      "       max(score) AS all_score_max",
      "FROM attempts",
      "GROUP BY team;",
      "```",
      "",
      "The count sees only passed rows, while max sees every row in its team. Moving `passed = 'yes'` to the query's WHERE would remove failed rows from both aggregate inputs and could change the maximum."
    ),
    examples: [
      lines(
        "Team A rows are `(yes, 70)`, `(no, 99)`, `(yes, 80)`. `count(*) FILTER (WHERE passed = 'yes')` is 2, while unfiltered `max(score)` is 99. A query-level WHERE on passed would instead make the maximum 80."
      ),
      lines(
        "For purchases 4, 12, and 20, `sum(amount) FILTER (WHERE amount >= 10)` is 32 while `count(*)` remains 3. The low purchase is excluded from only the filtered sum."
      ),
    ],
    problems: [
      written(
        "calculate-two",
        "Rows are `(open, 5)`, `(closed, 12)`, `(open, 8)` for `(state, cost)`. Calculate `count(*) FILTER (WHERE state = 'open')` and unfiltered `max(cost)` over all three rows.",
        "The answer must give filtered count 2 and unfiltered maximum 12, explaining that the closed row remains visible to max.",
        "The filtered count is 2. The unfiltered maximum is 12 because max still sees the closed row."
      ),
      written(
        "construct-query",
        "Write a grouped query over `sales(region, amount)` returning each region, the count of rows with `amount > 100` as `large_count`, and the maximum amount over all rows in that region.",
        "The answer must attach FILTER only to count, leave max unfiltered, group by region, and preserve the requested alias. Equivalent formatting is accepted.",
        "`SELECT region, count(*) FILTER (WHERE amount > 100) AS large_count, max(amount) FROM sales GROUP BY region;`"
      ),
      multipleChoice(
        "where-difference",
        "Rows have scores 40 failed, 70 passed, and 95 failed. Which result distinguishes a filtered pass count from an all-row maximum?",
        ["pass_count 1, max 95", "pass_count 1, max 70", "pass_count 3, max 95", "pass_count 2, max 70"],
        0,
        "Only one row passes the filtered count, while the unfiltered maximum still sees the failed score 95."
      ),
      written(
        "diagnose-moved-filter",
        "A query originally has `avg(value) FILTER (WHERE reliable = 'yes')` beside `count(*)`. A learner moves the reliability condition into the query's WHERE. Explain the effect on both aggregates.",
        "The answer must state that the original filters only avg, whereas query-level WHERE also removes unreliable rows from count (and every other downstream aggregate). It need not calculate values without supplied data.",
        "With FILTER, avg ignores unreliable rows but count still counts all query rows. In WHERE, unreliable rows leave the query before aggregation, so both avg and count lose them."
      ),
      multipleChoice(
        "review-attachment",
        "During delayed review, which expression counts only urgent rows without filtering a neighboring `max(wait_time)`?",
        ["`WHERE urgent = 'yes', count(*)`", "`count(*) FILTER (WHERE urgent = 'yes')`", "`HAVING urgent = 'yes'`", "`ORDER BY urgent`"],
        1,
        "FILTER attached to count restricts only that aggregate's inputs, leaving neighboring max unchanged.",
        true
      ),
      written(
        "review-group-values",
        "During delayed review, group X has values `(include yes, 3)`, `(include no, 10)`, `(include yes, 5)`. Calculate filtered `sum(value)` for include yes and unfiltered `count(*)`.",
        "The answer must give sum 8 and count 3, treating the excluded value 10 as absent only from the filtered sum.",
        "The filtered sum is 3 + 5 = 8. The unfiltered count is 3 because all three rows remain in the group."
        ,true
      ),
    ],
    keyPrerequisites: ["postgresql-grouped-aggregates", "postgresql-where-filter"],
    tags: ["postgresql", "sql", "aggregate", "filter"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.7 Aggregate Functions, FILTER example and explanation",
        source_atom: "`FILTER (WHERE ...)` removes rows only from the attached aggregate's input, unlike query-level WHERE, so neighboring aggregates can use different row sets.",
        learner_action: "Calculate or construct neighboring aggregates with distinct input scopes and diagnose a misplaced query-level filter.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.7 FILTER example",
      relationship: "One group fans out into aggregate-specific input lanes, only one of which applies the attached condition.",
      meaningful_visual: false,
      representation: "Side-by-side aggregate expressions and explicit input-set arithmetic",
      learner_action: "Write the rows seen by each aggregate before calculating it.",
      reason: "The two small input sets and calculations are more precise as side-by-side text; the broader aggregation-stage flow is already visualized in the prerequisite lesson.",
      text_alternative: "Each aggregate's complete input set is listed in prose.",
    },
    terms: [
      {
        term: "FILTER",
        first_learner_visible_use: "aggregate-FILTER exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as an aggregate-attached condition affecting only that call's inputs.",
      },
    ],
  }),

  lesson({
    id: "postgresql-update",
    title: "Targeted Row Updates",
    summary: "Apply `UPDATE ... SET ... WHERE ...` to change only the intended rows and derive their new values from old values when required.",
    kpTitle: "UPDATE applies each SET expression only to rows selected by WHERE",
    exposition: lines(
      "`UPDATE` changes existing rows. The `SET` clause states each new column value or expression; `WHERE` selects which rows receive those assignments.",
      "",
      "```sql",
      "UPDATE readings",
      "SET high_temp = high_temp - 2,",
      "    low_temp = low_temp - 2",
      "WHERE observed_on > '2026-05-01';",
      "```",
      "",
      "An expression such as `high_temp - 2` uses each selected row's old value to compute its replacement. Rows for which WHERE is false remain unchanged. Inspecting the table with a SELECT afterward can verify the intended new state; verification does not itself undo an overbroad update."
    ),
    examples: [
      lines(
        "Table `stock` has `(A, 10)`, `(B, 4)`, `(C, 7)` for `(sku, quantity)`. `UPDATE stock SET quantity = quantity + 3 WHERE sku = 'B';` changes only B to 7. A stays 10 and C stays 7 because their WHERE tests are false."
      ),
      lines(
        "Rows are `(T1, open, 2)` and `(T2, closed, 5)`. `UPDATE tasks SET priority = priority * 2, status = 'review' WHERE status = 'open';` turns T1 into `(review, 4)` and leaves T2 unchanged. Both assignments apply to the same selected row set."
      ),
    ],
    problems: [
      written(
        "trace-values",
        "Table `meters` has `(M1, 12, active)`, `(M2, 8, inactive)`, `(M3, 5, active)` for `(id, reading, state)`. Apply `UPDATE meters SET reading = reading + 10 WHERE state = 'active';` and list all resulting rows.",
        "The answer must change M1 to 22 and M3 to 15, leave M2 at 8, and preserve each state. Any row order is accepted.",
        "The new rows are `(M1, 22, active)`, `(M2, 8, inactive)`, and `(M3, 15, active)`."
      ),
      written(
        "construct-update",
        "Write an UPDATE that marks rows in `shipments` as `late` by setting `status = 'late'` only where `due_on < '2026-07-01'` and current `status = 'open'`.",
        "The answer must update shipments, set status to the supplied literal, and use both conditions joined by AND. Equivalent condition order and formatting are accepted.",
        "`UPDATE shipments SET status = 'late' WHERE due_on < '2026-07-01' AND status = 'open';`"
      ),
      multipleChoice(
        "row-expression",
        "Selected row quantity is 14. What value does `SET quantity = quantity - 4` store in that row?",
        ["4", "10", "14", "18"],
        1,
        "The assignment evaluates the old row value 14 minus 4, then stores 10."
      ),
      written(
        "diagnose-condition",
        "A correction should affect records dated after June 30, but the query uses `WHERE recorded_on < '2026-06-30'`. Diagnose the selected set and repair only the comparison condition.",
        "The answer must state that `<` selects earlier dates and replace it with a condition equivalent to `recorded_on > '2026-06-30'`. The boundary date itself remains excluded because the prompt says after.",
        "The current WHERE selects dates before June 30, the opposite side. Use `WHERE recorded_on > '2026-06-30'`."
      ),
      multipleChoice(
        "review-multiple-set",
        "During delayed review, which clause decreases both `low` and `high` by 1 for each selected row?",
        ["`SET low = 1, high = 1`", "`SET low = low - 1, high = high - 1`", "`WHERE low - high = 1`", "`ORDER BY low, high`"],
        1,
        "Each assignment must derive the new value from that row's prior column value minus 1.",
        true
      ),
      written(
        "review-verify",
        "During delayed review, after updating only order `O7`, write a SELECT that verifies `order_id`, `status`, and `total` for exactly that order, and explain what the check can establish.",
        "The answer must select the three requested columns from orders with `WHERE order_id = 'O7'`. The explanation should say it observes the resulting row, not that SELECT reverses changes.",
        "`SELECT order_id, status, total FROM orders WHERE order_id = 'O7';` It displays O7's stored post-update values so they can be checked; it does not undo the update."
        ,true
      ),
    ],
    keyPrerequisites: ["postgresql-where-filter"],
    tags: ["postgresql", "sql", "update", "data-change"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.8 Updates",
        source_atom: "`UPDATE` changes selected existing rows; SET expressions can derive multiple replacement column values from each row, WHERE restricts the affected rows, and SELECT can inspect the new state.",
        learner_action: "Construct or trace a fresh conditional update and verify exactly which row values change.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.8 Updates",
      relationship: "WHERE partitions rows into changed and unchanged sets, and each SET expression transforms an old value into a new value.",
      meaningful_visual: false,
      representation: "Before/after row tuples plus an aligned SQL SET block",
      learner_action: "Evaluate WHERE per row, then calculate each assignment only for the selected rows.",
      reason: "The small state transition is fully inspectable in before/after tuples; a separate visual would repeat the same three-row mapping.",
      text_alternative: "All old and new values are stated explicitly.",
    },
    terms: [
      {
        term: "UPDATE",
        first_learner_visible_use: "update exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as changing existing rows; the next sentence assigns roles to SET and WHERE.",
      },
      {
        term: "SET clause",
        first_learner_visible_use: "update exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is defined as specifying each replacement value or expression and illustrated in the code block.",
      },
    ],
  }),

  lesson({
    id: "postgresql-delete",
    title: "Safe Row Deletion",
    summary: "Write a `DELETE` qualification that removes exactly the intended rows and recognize the all-row effect of an unqualified deletion.",
    kpTitle: "DELETE removes every row whose WHERE condition is true",
    exposition: lines(
      "`DELETE FROM table WHERE condition;` removes existing rows selected by the WHERE condition while leaving the table object in place.",
      "",
      "```sql",
      "DELETE FROM sessions",
      "WHERE expired = 'yes';",
      "```",
      "",
      "The boundary is critical: `DELETE FROM sessions;` has no qualification, so it removes **all rows** and leaves the table empty. PostgreSQL does not request confirmation for that statement. An omitted WHERE is not shorthand for ‘ask me which rows.’"
    ),
    examples: [
      lines(
        "Table `alerts` contains `(A1, closed)`, `(A2, open)`, and `(A3, closed)`. `DELETE FROM alerts WHERE state = 'closed';` removes A1 and A3; A2 remains and the alerts table still exists."
      ),
      lines(
        "Table `scratch` has five rows. `DELETE FROM scratch;` removes all five without a confirmation prompt. If the intent was only to remove rows with `batch = 4`, the missing WHERE makes the operation overbroad."
      ),
    ],
    problems: [
      written(
        "trace-delete",
        "Rows `(C1, east)`, `(C2, west)`, `(C3, east)` are in `contacts(id, region)`. Apply `DELETE FROM contacts WHERE region = 'east';` and list the remaining rows.",
        "The answer must remove C1 and C3 and leave `(C2, west)` only. It must not claim the contacts table itself is dropped.",
        "The remaining table contains `(C2, west)` only; the contacts table remains."
      ),
      written(
        "construct-delete",
        "Write a DELETE that removes rows from `queue` only when `handled = 'yes'` and `handled_on < '2026-01-01'`.",
        "The answer must delete from queue and join the two supplied conditions with AND. Equivalent condition order and formatting are accepted.",
        "`DELETE FROM queue WHERE handled = 'yes' AND handled_on < '2026-01-01';`"
      ),
      multipleChoice(
        "unqualified-effect",
        "What does `DELETE FROM logs;` do under the tutorial's stated rule?",
        ["Removes only duplicate rows", "Removes every row from logs without asking for confirmation", "Drops the logs database", "Removes the first row only"],
        1,
        "Without WHERE, every row qualifies for deletion and PostgreSQL does not add a confirmation step."
      ),
      written(
        "diagnose-missing-where",
        "The intent is ‘remove test accounts where `kind = 'test'`’, but a proposed statement is `DELETE FROM accounts;`. Diagnose the exact missing constraint and repair the SQL.",
        "The response must identify the missing WHERE qualification and give `DELETE FROM accounts WHERE kind = 'test';` or an equivalent literal form.",
        "The proposed statement selects all rows because it has no WHERE. Use `DELETE FROM accounts WHERE kind = 'test';`."
      ),
      multipleChoice(
        "review-table-boundary",
        "During delayed review, which statement removes canceled rows while preserving table `bookings`?",
        ["`DROP TABLE bookings;`", "`dropdb bookings`", "`DELETE FROM bookings WHERE state = 'canceled';`", "`DELETE DATABASE bookings;`"],
        2,
        "A qualified DELETE targets matching rows and leaves the bookings table object in place.",
        true
      ),
      written(
        "review-strict-boundary",
        "During delayed review, a policy says delete readings older than `2025-01-01` but retain readings exactly on that date. Write the qualification and explain the comparison boundary.",
        "The answer must use `WHERE read_on < '2025-01-01'` and explicitly state that strict less-than excludes the boundary date itself.",
        "Use `DELETE FROM readings WHERE read_on < '2025-01-01';`. The `<` condition removes earlier dates but is false for exactly 2025-01-01."
        ,true
      ),
    ],
    keyPrerequisites: ["postgresql-where-filter"],
    tags: ["postgresql", "sql", "delete", "safety"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §2.9 Deletions",
        source_atom: "`DELETE` removes rows selected by its WHERE condition; without a qualification it removes every row from the table, leaving the table empty, and PostgreSQL does not ask for confirmation.",
        learner_action: "Trace or repair a fresh DELETE so its condition matches the intended row boundary and recognize an unqualified all-row deletion.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §2.9 Deletions",
      relationship: "WHERE partitions table rows into removed and retained sets; omitting it makes the removed set equal the whole table.",
      meaningful_visual: false,
      representation: "Before/after row lists and a side-by-side qualified/unqualified SQL contrast",
      learner_action: "Evaluate the condition for every row and enumerate survivors before accepting the statement.",
      reason: "Exact row membership and the visibly missing WHERE are clearest in literal code and tuples.",
      text_alternative: "All affected and retained rows are named in text.",
    },
    terms: [
      {
        term: "DELETE",
        first_learner_visible_use: "delete exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as removing WHERE-selected rows while keeping the table object.",
      },
    ],
  }),

  lesson({
    id: "postgresql-view",
    title: "Named Query Interfaces",
    summary: "Define a view over a useful query so consumers can read a stable interface without repeating its underlying table logic.",
    kpTitle: "A view gives a query a reusable table-like name",
    exposition: lines(
      "A **view** names a query and can be referenced much like an ordinary table:",
      "",
      "```sql",
      "CREATE VIEW shipment_summary AS",
      "SELECT shipments.id, carriers.name, shipments.sent_on",
      "FROM shipments JOIN carriers",
      "  ON shipments.carrier_code = carriers.code;",
      "```",
      "",
      "Consumers can then use `SELECT * FROM shipment_summary;` without repeating the join. A view encapsulates underlying table structure behind a consistent interface, which helps when implementation details evolve. Views can be used in most places a real table can be used, and a view can be built on another view.",
      "",
      "A view does not make an incorrect underlying query correct: its exposed rows and columns follow the named query."
    ),
    examples: [
      lines(
        "An application repeatedly needs member name plus current loan due date. `CREATE VIEW current_loans AS SELECT members.name, loans.due_on FROM loans JOIN members ON loans.member_id = members.id;` gives that join a reusable interface. A report can read `current_loans` without knowing both base-table names."
      ),
      lines(
        "View `active_orders` exposes only open orders. A second view `large_active_orders` can select from `active_orders` where total is above 500. The second interface builds on the first rather than duplicating its open-order condition."
      ),
    ],
    problems: [
      written(
        "construct-view",
        "A query repeatedly returns `students.name` and `courses.title` by joining `enrollments` to both tables on their supplied IDs. Write a `CREATE VIEW enrollment_names AS` statement using these joins: `enrollments.student_id = students.id` and `enrollments.course_id = courses.id`.",
        "The answer must define enrollment_names, select the requested qualified columns, and include both supplied join equalities. Equivalent join order and harmless aliases are accepted.",
        "```sql\nCREATE VIEW enrollment_names AS\nSELECT students.name, courses.title\nFROM enrollments\nJOIN students ON enrollments.student_id = students.id\nJOIN courses ON enrollments.course_id = courses.id;\n```"
      ),
      multipleChoice(
        "reuse-interface",
        "After view `open_tickets` is defined, which query reads its exposed columns through the view interface?",
        ["`SELECT * FROM open_tickets;`", "`CREATE TABLE open_tickets;`", "`dropdb open_tickets`", "`INSERT VIEW open_tickets`"],
        0,
        "A view can be referenced in SELECT like an ordinary table-like source."
      ),
      written(
        "encapsulation",
        "An application reads view `customer_totals(customer_id, total)` while base tables are reorganized. State the interface property the database designer must preserve so the application need not learn the new structure.",
        "The answer must say the view should continue exposing the expected customer_id and total meanings/shape while its underlying query can be revised. It must not claim every base-table change is automatically harmless.",
        "Revise the view's query so customer_totals still exposes customer_id and the corresponding total with the same meanings. The base-table implementation can change behind that stable interface."
      ),
      multipleChoice(
        "bad-underlying-query",
        "A view's underlying join accidentally omits unmatched orders. Naming it `all_orders` does what?",
        ["Automatically restores the missing rows", "Exposes the same incomplete query result under a misleading name", "Converts it to a full outer join", "Rejects every SELECT"],
        1,
        "A view encapsulates its query but does not change the query's semantics or repair missing rows."
      ),
      written(
        "review-view-on-view",
        "During delayed review, view `recent_sales` already exposes `(region, amount)` for the current month. Write a new view `large_recent_sales` that selects those two fields from `recent_sales` only where amount exceeds 1000.",
        "The answer must define a view over the existing view and include `WHERE amount > 1000`. Equivalent explicit column qualification is accepted.",
        "`CREATE VIEW large_recent_sales AS SELECT region, amount FROM recent_sales WHERE amount > 1000;`"
        ,true
      ),
      multipleChoice(
        "review-purpose",
        "During delayed review, which situation most directly motivates a view in the tutorial?",
        ["A useful multi-table query is repeated and should have a stable table-like name", "A client executable is missing", "A database must be physically deleted", "A row order must be randomized"],
        0,
        "Views name and encapsulate useful queries so consumers can reuse a consistent interface.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-inner-join", "postgresql-join-qualification"],
    tags: ["postgresql", "sql", "view", "interface"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.1 Introduction and §3.2 Views",
        source_atom: "A view gives a query a reusable table-like name, hides evolving table structure behind a consistent interface, can appear in most table positions, and can be built on another view.",
        learner_action: "Define or evaluate a fresh view interface over an underlying query while preserving its exposed semantics.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.2 Views",
      relationship: "A stable named interface sits between consumers and a replaceable underlying query over base tables.",
      meaningful_visual: false,
      representation: "Layered SQL definitions with consumer query shown after the CREATE VIEW block",
      learner_action: "Compare the view's exposed columns with the fields expected by a consumer.",
      reason: "The exact interface and query are compact code, and a separate architecture diagram would repeat a simple two-layer relationship.",
      text_alternative: "The consumer/view/base-query layers are named explicitly in prose.",
    },
    terms: [
      {
        term: "view",
        first_learner_visible_use: "view exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "It is defined as a name for a query that can be referenced like a table and demonstrated with CREATE VIEW followed by SELECT.",
      },
      {
        term: "encapsulates",
        first_learner_visible_use: "view exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The same sentence explains it as hiding underlying table structure behind a consistent interface.",
      },
    ],
  }),

  lesson({
    id: "postgresql-foreign-key",
    title: "Database-Enforced References",
    summary: "Define and test a foreign key so every child reference names an existing parent key.",
    kpTitle: "A foreign key rejects child rows whose referenced parent key is absent",
    exposition: lines(
      "**Referential integrity** means that a stored reference points to a valid target row. PostgreSQL can enforce this relationship instead of relying on application code to check before every insert.",
      "",
      "```sql",
      "CREATE TABLE departments (",
      "    code varchar(20) PRIMARY KEY",
      ");",
      "",
      "CREATE TABLE employees (",
      "    name varchar(80),",
      "    department_code varchar(20) REFERENCES departments(code)",
      ");",
      "```",
      "",
      "The parent `PRIMARY KEY` identifies each department code. The child `REFERENCES` clause is a foreign-key constraint: inserting or updating an employee with a department code absent from `departments(code)` is rejected. PostgreSQL offers more finely tuned foreign-key behavior, but that detail lies beyond this tutorial's simple case."
    ),
    examples: [
      lines(
        "Parent table `categories` contains keys C1 and C2. Child insert `(item I7, category C2)` satisfies the reference and can proceed. `(item I8, category C9)` is rejected because no parent key C9 exists; the database prevents the orphan reference."
      ),
      lines(
        "If parent key `north` exists, two child weather rows may both reference north. A primary key makes the parent target unique; it does not limit the number of child rows that can reference that target."
      ),
    ],
    problems: [
      multipleChoice(
        "accept-child",
        "Parent `teams(code)` contains A and B. Which child row for `players(name, team_code)` satisfies `team_code REFERENCES teams(code)`?",
        ["`('Mia', 'C')`", "`('Noa', 'B')`", "`('Oli', 'D')`", "`('Paz', 'Z')`"],
        1,
        "B is present in the supplied parent key set, so Noa's reference has a valid target."
      ),
      written(
        "diagnose-error",
        "A child insert uses `warehouse_code = 'W9'`. Parent table `warehouses(code)` currently contains W1 and W2. Diagnose the referential-integrity failure and state one data change that would make that exact W9 reference valid.",
        "The answer must identify the absent W9 parent key and state that a valid parent W9 row must exist before the child reference (or the child must reference an existing key, but the prompt asks to preserve exact W9)."
        ,"The insert is rejected because W9 is absent from warehouses(code). To preserve the exact W9 reference, first create the legitimate parent warehouse row with code W9, then insert the child."
      ),
      written(
        "construct-schema",
        "A publisher needs parent table `authors` keyed by `author_id int` and child table `books` whose `author_id` must name an existing author. Write both table definitions; `books` also needs `title varchar(100)`.",
        "The answer must create both tables in parent-before-child form and use the supplied primary-key and REFERENCES declarations. Equivalent whitespace and keyword case are accepted.",
        "```sql\nCREATE TABLE authors (author_id int PRIMARY KEY);\nCREATE TABLE books (\n    title varchar(100),\n    author_id int REFERENCES authors(author_id)\n);\n```"
      ),
      multipleChoice(
        "many-children",
        "Parent key D1 exists. Two different child rows both reference D1. What does the simple foreign-key rule imply?",
        ["The second child must be rejected because a parent can have one child", "Both references can be valid because each points to an existing parent", "The parent key stops being primary", "The child rows merge automatically"],
        1,
        "The rule checks existence of the referenced parent target; multiple child rows may reference that same unique parent key."
      ),
      multipleChoice(
        "review-missing-parent",
        "During delayed review, valid course keys are CS1, MA2, and HI3. Which enrollment reference is rejected by `course_code REFERENCES courses(code)`?",
        ["CS1", "HI3", "AR4", "MA2"],
        2,
        "AR4 is the only supplied child reference absent from the parent key set.",
        true
      ),
      written(
        "review-application-check",
        "During delayed review, an application checks for parent key P7 and then plans to insert a child, but the database schema has no foreign key. Explain what declarative REFERENCES adds to this design at the database boundary.",
        "The answer must say PostgreSQL itself enforces the relationship for inserts/updates regardless of which client writes, rejecting absent parent keys. It need not discuss concurrency details beyond the source.",
        "A REFERENCES constraint makes the server enforce that every child key has a parent, even when a different application or tool writes the row. An absent P7 is rejected at the database boundary rather than depending only on one client's check."
        ,true
      ),
    ],
    keyPrerequisites: ["postgresql-table-definition", "postgresql-row-insertion"],
    tags: ["postgresql", "sql", "foreign-key", "integrity"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.3 Foreign Keys",
        source_atom: "A primary-key parent plus a child REFERENCES declaration lets PostgreSQL maintain referential integrity by rejecting an insert or update whose referenced key is absent; detailed tuning is deferred.",
        learner_action: "Construct or test a fresh parent/child reference and diagnose a rejected orphan key.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.3 Foreign Keys",
      relationship: "Every child foreign-key value must connect to one existing parent-key value.",
      meaningful_visual: true,
      representation: "postgresql-foreign-key-map attached to the first worked example",
      learner_action: "Trace each child key to the parent-key set and identify the unconnected reference PostgreSQL rejects.",
      text_alternative: "The worked example lists the parent keys, valid child reference, and absent orphan key in prose.",
    },
    terms: [
      {
        term: "referential integrity",
        first_learner_visible_use: "foreign-key exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as ensuring a stored reference points to a valid target row.",
      },
      {
        term: "primary key",
        first_learner_visible_use: "foreign-key SQL block",
        classification: "defined-locally",
        definition_or_prerequisite: "The paragraph after the code defines it here as the unique identifying parent code used as a reference target.",
      },
      {
        term: "foreign-key constraint",
        first_learner_visible_use: "foreign-key exposition, final paragraph",
        classification: "defined-locally",
        definition_or_prerequisite: "It is equated with the REFERENCES clause and its rejection behavior for absent parent keys.",
      },
    ],
  }),

  lesson({
    id: "postgresql-transaction-atomicity",
    title: "All-or-Nothing Database Work",
    summary: "Decide whether a multi-step business operation must commit as one unit or leave no partial effect after failure.",
    kpTitle: "Transaction atomicity makes several steps take effect together or not at all",
    exposition: lines(
      "A **transaction** bundles database steps into one operation. Its atomic, or **all-or-nothing**, guarantee means that either every step takes effect or none does if the operation cannot complete.",
      "",
      "A transfer illustrates the need: debit one account, update its branch total, credit another account, and update the other branch total. A failure after only the credit would create money; a failure after only the debit would lose it. Treating the four updates as one transaction prevents those partial outcomes from becoming the operation's final effect.",
      "",
      "Atomicity is about the unit of effect, not about making an invalid business decision correct. The application must still decide whether the complete operation is allowed."
    ),
    examples: [
      lines(
        "An inventory move requires subtracting 6 units from warehouse A and adding 6 to warehouse B. If the add fails, committing only the subtraction would lose stock. Atomic handling yields one of two acceptable final states: both quantities change by 6, or both stay as before."
      ),
      lines(
        "Creating an order header plus three required order lines is one business operation. If line 3 violates a constraint, atomicity prevents the header and first two lines from becoming a partial order; the operation can leave none of its steps effective."
      ),
    ],
    problems: [
      multipleChoice(
        "acceptable-state",
        "A points transfer must subtract 20 from account A and add 20 to account B. Which failure outcome satisfies all-or-nothing atomicity?",
        ["A loses 20 while B is unchanged", "A is unchanged while B gains 20", "Both balances remain unchanged", "A loses 10 and B gains 20"],
        2,
        "If the operation cannot complete, atomicity permits none of its steps to affect the final state; both unchanged is the supplied valid failure outcome."
      ),
      written(
        "identify-unit",
        "A seat purchase must mark seat 14 unavailable and create the buyer's ticket row. Explain why these two writes form one atomic unit and state the two acceptable final-state patterns.",
        "The answer must link both writes to one purchase and allow only both applied or neither applied. It must reject a reserved seat without a ticket and a ticket for an available seat.",
        "The reservation and ticket represent one purchase. A valid final state has both seat 14 unavailable and the ticket present, or—after failure—has the seat still available and no ticket."
      ),
      multipleChoice(
        "partial-failure",
        "An operation inserts an invoice and then its required payment record. The second step fails. What does atomicity require for the first insert?",
        ["It must remain as a partial invoice", "It must have no final effect with the failed operation", "It must be duplicated", "It must become a view"],
        1,
        "The failed multi-step operation cannot leave the earlier invoice step effective by itself."
      ),
      written(
        "business-rule-boundary",
        "A complete transaction transfers 500 credits from an account that is allowed to go negative. Explain whether atomicity alone decides that the overdraft is acceptable.",
        "The answer must distinguish completeness from business validity: atomicity can ensure all transfer steps occur together, but a separate application or database rule decides whether a negative balance is permitted.",
        "Atomicity says the debit and credit take effect together; it does not decide whether a 500-credit overdraft is allowed. That requires a separate business or integrity rule."
      ),
      written(
        "review-three-steps",
        "During delayed review, enrolling a student must add an enrollment row, decrement one available seat, and add a billing item. The billing step fails. State the atomic failure outcome for all three database effects.",
        "The answer must leave no enrollment row, leave the seat count unchanged, and create no billing item. It must not retain the first two successful steps.",
        "None of the operation's effects should remain: no enrollment, no seat decrement, and no billing item.",
        true
      ),
      multipleChoice(
        "review-success",
        "During delayed review, when a four-step atomic operation succeeds, how many of its required steps may appear in the committed final effect?",
        ["Exactly one", "Any three", "All four", "None, even on success"],
        2,
        "A successful atomic unit takes effect completely, so all four required steps appear together.",
        true
      ),
    ],
    keyPrerequisites: [],
    tags: ["postgresql", "transaction", "atomicity"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.4 Transactions, paragraphs 1-4",
        source_atom: "A transaction bundles several updates into one atomic operation so a failure leaves none of the steps effective; the bank transfer illustrates the unacceptable partial states.",
        learner_action: "Classify fresh multi-step outcomes as complete, fully canceled, or invalidly partial.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.4 bank-transfer atomicity example",
      relationship: "Several required writes share one success/failure boundary, eliminating partial final states.",
      meaningful_visual: true,
      representation: "postgresql-transaction-atomicity-map attached to the first worked example",
      learner_action: "Compare the two allowed final-state lanes with the crossed-out partial-update lanes.",
      text_alternative: "The exposition and worked example enumerate the complete, unchanged, and invalid partial states in prose.",
    },
    terms: [
      {
        term: "transaction",
        first_learner_visible_use: "transaction-atomicity exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as a bundle of database steps treated as one operation.",
      },
      {
        term: "atomic",
        first_learner_visible_use: "transaction-atomicity exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is immediately equated with all-or-nothing effect and applied to concrete multi-step states.",
      },
    ],
  }),

  lesson({
    id: "postgresql-transaction-durability",
    title: "Durable Transaction Completion",
    summary: "Distinguish an acknowledged committed transaction from in-progress work when reasoning about a later crash.",
    kpTitle: "A completed transaction is recorded permanently before acknowledgment",
    exposition: lines(
      "A transactional database promises that once it reports a transaction complete, the transaction's updates have been recorded in permanent storage and will not disappear merely because a crash follows.",
      "",
      "The key boundary is the completion acknowledgment. Before that boundary, an open or failing transaction is not promised as a completed outcome. After PostgreSQL acknowledges completion, the durability guarantee says the committed effect survives a subsequent crash.",
      "",
      "Durability does not mean a client can assume success after losing its connection before receiving an outcome; that uncertain communication case needs recovery logic beyond the simple tutorial guarantee."
    ),
    examples: [
      lines(
        "A withdrawal transaction is committed and PostgreSQL reports completion. Power fails one second later. The durability guarantee requires the committed debit to remain recorded after recovery rather than vanish because the crash was soon after acknowledgment."
      ),
      lines(
        "A client sends updates but the transaction has not been reported complete when an error aborts it. Durability does not promote those in-progress changes into a committed result; the guarantee is tied to completed, acknowledged work."
      ),
    ],
    problems: [
      multipleChoice(
        "post-ack-crash",
        "PostgreSQL reports a deposit transaction complete, then the server crashes immediately. Which expectation follows from durability?",
        ["The deposit may vanish because less than a minute passed", "The committed deposit remains recorded after recovery", "Every open transaction also becomes committed", "The client must repeat the deposit unconditionally"],
        1,
        "Completion is acknowledged only after the transaction's updates are recorded durably, so a later crash must not erase the committed deposit."
      ),
      written(
        "boundary-timeline",
        "A timeline is: update sent → transaction acknowledged complete → crash. Identify the durability boundary and state what must survive.",
        "The answer must identify the completion acknowledgment as the relevant boundary and state that the transaction's committed updates survive the later crash.",
        "The boundary is acknowledged complete. Because the crash occurs afterward, the transaction's committed updates must still be present after recovery."
      ),
      multipleChoice(
        "open-work",
        "A transaction is still open and has not been reported complete when the database fails. What does the tutorial's durability statement alone guarantee about those changes?",
        ["They are a completed durable result", "It makes no completed-transaction durability promise for them", "They must be visible to every client", "They become a view"],
        1,
        "The stated durability promise applies once a transaction is completed and acknowledged, not to uncompleted work."
      ),
      written(
        "diagnose-repeat",
        "A client received a clear successful completion acknowledgment for payment P8, then the server crashed. Explain why blindly resending P8 conflicts with the durability guarantee's expected state.",
        "The answer must say the acknowledged payment is expected to remain committed, so an unconditional resend risks a duplicate logical payment; it may recommend checking or deduplication without requiring a particular API.",
        "P8 should already be durable because success was acknowledged before the crash. Resending without checking could apply the logical payment twice, so recovery should verify or deduplicate rather than assume loss."
      ),
      written(
        "review-permanent",
        "During delayed review, a cash-withdrawal transaction is acknowledged at 14:02 and a crash occurs at 14:03. State the required recovered-balance behavior and the evidence that supports it.",
        "The answer must say the withdrawal remains reflected and cite acknowledgment before the crash as the durability evidence.",
        "The recovered balance must still include the withdrawal. PostgreSQL acknowledged completion at 14:02, before the 14:03 crash.",
        true
      ),
      multipleChoice(
        "review-order",
        "During delayed review, which event order provides the tutorial's clear durability guarantee?",
        ["Crash → send update → no acknowledgment", "Send update → acknowledgment → crash", "Send update → crash → unknown response", "Open transaction → inspect intermediate row"],
        1,
        "The committed acknowledgment precedes the crash, placing the transaction on the durable side of the stated boundary.",
        true
      ),
    ],
    keyPrerequisites: [],
    tags: ["postgresql", "transaction", "durability"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.4 Transactions, durability paragraph",
        source_atom: "Before PostgreSQL reports a transaction complete, its updates are logged to permanent storage so an acknowledged committed result survives a later crash.",
        learner_action: "Use a fresh acknowledgment/crash timeline to determine which database effect must survive recovery.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.4 durability paragraph",
      relationship: "The completion acknowledgment divides in-progress work from a committed effect that must survive a later crash.",
      meaningful_visual: false,
      representation: "Short ordered event timelines with the acknowledgment boundary named",
      learner_action: "Locate the crash before or after acknowledgment and infer only the supported durability claim.",
      reason: "A three-event textual timeline preserves the exact evidence and avoids implying extra recovery states not covered by the tutorial.",
      text_alternative: "The timeline is already presented as ordered text.",
    },
    terms: [
      {
        term: "durability",
        first_learner_visible_use: "transaction-durability exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The first paragraph gives the operational definition: acknowledged completion survives a later crash because it is recorded permanently.",
      },
      {
        term: "completion acknowledgment",
        first_learner_visible_use: "transaction-durability exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is the database's report that the transaction completed, explicitly used as the durability boundary.",
      },
    ],
  }),

  lesson({
    id: "postgresql-transaction-visibility",
    title: "Concurrent Transaction Visibility",
    summary: "Predict what another database session may observe before and after a transaction completes.",
    kpTitle: "Uncommitted changes remain invisible to other transactions until completion",
    exposition: lines(
      "When transactions run concurrently, one transaction must not observe another's incomplete multi-step state. Updates made so far by an open transaction are invisible to other transactions; when the transaction completes, its committed updates become visible together.",
      "",
      "For a transfer, a simultaneous report must not count a debit from one branch without the matching credit to another. Before completion it sees the prior committed state. After completion it can see the complete new state, not an intermediate mixture.",
      "",
      "This lesson models the tutorial's high-level visibility guarantee. Detailed isolation levels and their additional behaviors are outside the declared tutorial scope."
    ),
    examples: [
      lines(
        "Session A subtracts 30 from stock room X and has not yet added 30 to room Y. Session B totals inventory while A's transaction remains open. B must not see only the subtraction. It sees the earlier committed pair until A completes, after which both changes become visible together."
      ),
      lines(
        "Session A changes an order status and adds its audit record inside one transaction. Before completion, session B does not see either in-progress change. After completion, B can observe the new status and audit row as one committed outcome."
      ),
    ],
    problems: [
      multipleChoice(
        "open-transfer",
        "Session A has debited Alice but has not yet credited Bob inside an open transaction. What may session B observe under the tutorial's visibility model?",
        ["The debit alone", "The credit alone", "The previously committed balances, not A's incomplete changes", "A random half of each change"],
        2,
        "Other transactions do not see the incomplete updates of the open transaction, preventing a partial transfer view."
      ),
      written(
        "before-after",
        "A transaction changes two related rows from `(available 5, reserved 0)` to `(available 4, reserved 1)`. State what another session may see before completion and after completion.",
        "The answer must give the old complete pair before completion and the new complete pair after completion, rejecting mixed `(4,0)` or `(5,1)` observations from the open transaction.",
        "Before completion the other session sees `(5,0)`. After completion it can see `(4,1)`. It does not see the mixed intermediate pairs from the open transaction."
      ),
      multipleChoice(
        "simultaneous-visibility",
        "When do a committed transaction's several updates become visible to other sessions in the tutorial model?",
        ["One by one as each UPDATE text is typed", "Together when the transaction completes", "Only after every client disconnects", "Before BEGIN"],
        1,
        "The tutorial states that open changes are invisible and completed updates become visible simultaneously."
      ),
      written(
        "diagnose-report",
        "A report claims it saw the source account debit from another open transaction but not the destination credit. Explain why that observation contradicts the high-level transaction visibility guarantee being taught.",
        "The answer must state that both writes belong to the open transaction and should be invisible together until completion; the report should see the prior committed state or the complete new state.",
        "An external report should not see either in-progress write. It should see balances from before the transfer until completion, then both debit and credit together."
      ),
      written(
        "review-concurrent-total",
        "During delayed review, transaction A subtracts 8 from branch N and adds 8 to branch S. While A is open, transaction B totals both branches. State the visibility-safe total behavior.",
        "The answer must say B cannot include only one side; it sees the prior committed values for both under the tutorial model, so the total is not distorted by an intermediate transfer state.",
        "B sees neither open change, so it totals the prior committed N and S balances. It cannot include only the subtraction or only the addition.",
        true
      ),
      multipleChoice(
        "review-after-completion",
        "During delayed review, after transaction A completes a two-row update, which state may a new query in session B observe?",
        ["Only A's first update", "Only A's second update", "The complete committed two-row outcome", "No committed data at all"],
        2,
        "After completion, all of the transaction's committed updates become visible as one outcome.",
        true
      ),
    ],
    keyPrerequisites: [],
    tags: ["postgresql", "transaction", "concurrency", "visibility"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.4 Transactions, concurrent-visibility paragraphs",
        source_atom: "Open transaction updates are invisible to other transactions, and all committed updates become visible together so concurrent work cannot observe a partial multi-step state.",
        learner_action: "Predict the before/after observations of a separate session around a fresh transaction-completion boundary.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.4 concurrent-visibility paragraphs",
      relationship: "Two session timelines cross a completion boundary: one writes privately, while the other switches from the old complete state to the new complete state.",
      meaningful_visual: true,
      representation: "postgresql-transaction-visibility-map attached to the first worked example",
      learner_action: "Trace both session lanes and mark which state the reader can observe on each side of completion.",
      text_alternative: "The example states the old state, in-progress writes, completion point, and new visible state in prose.",
    },
    terms: [
      {
        term: "concurrent transactions",
        first_learner_visible_use: "transaction-visibility exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "They are introduced as transactions running at the same time, with separate-session examples immediately following.",
      },
      {
        term: "committed state",
        first_learner_visible_use: "transaction-visibility exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is the completed database state visible outside the transaction, contrasted with an intermediate open state.",
      },
    ],
  }),

  lesson({
    id: "postgresql-transaction-blocks",
    title: "Transaction Outcome Control",
    summary: "Use `BEGIN`, `COMMIT`, or `ROLLBACK` to choose whether a block's completed SQL changes become effective.",
    kpTitle: "BEGIN opens a block whose changes COMMIT keeps or ROLLBACK cancels",
    exposition: lines(
      "PostgreSQL surrounds an explicit transaction block with `BEGIN` and either `COMMIT` or `ROLLBACK`:",
      "",
      "```sql",
      "BEGIN;",
      "UPDATE accounts SET balance = balance - 40 WHERE name = 'A';",
      "UPDATE accounts SET balance = balance + 40 WHERE name = 'B';",
      "COMMIT;",
      "```",
      "",
      "`COMMIT` completes the block and keeps its changes. `ROLLBACK` cancels the block's changes instead—for example after discovering an invalid negative balance. Every PostgreSQL statement runs in a transaction: without an explicit BEGIN, each individual successful statement has an implicit transaction around it.",
      "",
      "Some client libraries issue transaction commands automatically, so tool-specific behavior must be checked rather than inferred from missing text in application code."
    ),
    examples: [
      lines(
        "A block begins, decreases bin A by 2, increases bin B by 2, then reaches COMMIT. Both updates become the block's committed outcome. Replacing COMMIT with ROLLBACK cancels both, not just the most recent statement."
      ),
      lines(
        "A standalone `UPDATE counters SET value = value + 1 WHERE id = 4;` has no explicit BEGIN. PostgreSQL still treats the successful statement as its own implicit transaction. It is not outside transaction handling."
      ),
    ],
    problems: [
      multipleChoice(
        "choose-rollback",
        "A transaction block has applied two updates, then validation finds the resulting balance violates a rule. Which command cancels the block's changes?",
        ["`COMMIT;`", "`ROLLBACK;`", "`SELECT;`", "`DISTINCT;`"],
        1,
        "ROLLBACK chooses the cancel outcome for the open transaction block."
      ),
      written(
        "construct-block",
        "Wrap these two supplied statements in one explicit transaction block that keeps both if successful: `UPDATE stock SET qty = qty - 1 WHERE id = 'A';` and `UPDATE stock SET qty = qty + 1 WHERE id = 'B';`.",
        "The answer must place BEGIN before both statements and COMMIT after both. It must not commit between them.",
        "```sql\nBEGIN;\nUPDATE stock SET qty = qty - 1 WHERE id = 'A';\nUPDATE stock SET qty = qty + 1 WHERE id = 'B';\nCOMMIT;\n```"
      ),
      multipleChoice(
        "implicit-statement",
        "No explicit BEGIN is written around one successful DELETE statement. How does PostgreSQL treat it according to the tutorial?",
        ["As nontransactional work", "As an individual implicit transaction", "As an unfinished savepoint", "As a view definition"],
        1,
        "PostgreSQL wraps each standalone statement in an implicit transaction when no explicit block is open."
      ),
      written(
        "trace-rollback",
        "Initial values are X=10 and Y=4. A block begins, sets X=7, sets Y=7, then executes ROLLBACK. State the final values and why.",
        "The answer must restore X=10 and Y=4 because ROLLBACK cancels every change in the transaction block.",
        "Final X=10 and Y=4. Both assignments were inside the open block, and ROLLBACK canceled the block rather than preserving either intermediate value."
      ),
      written(
        "review-commit",
        "During delayed review, initial count is 5. Inside BEGIN, two statements add 2 and then multiply by 3; COMMIT follows. Calculate the committed count using statement order.",
        "The answer must calculate `(5 + 2) * 3 = 21` and state that COMMIT keeps that completed block outcome.",
        "The first statement produces 7, the second produces 21, and COMMIT keeps count 21.",
        true
      ),
      multipleChoice(
        "review-client-library",
        "During delayed review, application code shows no literal BEGIN, but its client library documentation says it opens blocks automatically. Which conclusion is justified?",
        ["The statements cannot be transactional", "The library may provide a transaction block despite no literal BEGIN in the application text", "Every statement is permanently rolled back", "PostgreSQL ignores client commands"],
        1,
        "The tutorial warns that client libraries can issue BEGIN and COMMIT automatically, so their documented behavior controls this case.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-transaction-atomicity", "postgresql-update"],
    tags: ["postgresql", "transaction", "begin", "commit", "rollback"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.4 Transactions, BEGIN/COMMIT/ROLLBACK paragraphs and client-library note",
        source_atom: "`BEGIN` opens an explicit transaction block, `COMMIT` keeps it, `ROLLBACK` cancels it, standalone statements run in implicit transactions, and some client libraries issue block commands automatically.",
        learner_action: "Construct or trace a fresh transaction block and choose its outcome-control command from supplied evidence.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.4 transaction-block control",
      relationship: "A block branches at its outcome command to committed changes or the unchanged starting state.",
      meaningful_visual: false,
      representation: "Language-tagged SQL block plus explicit before/commit/rollback state traces",
      learner_action: "Follow every statement between BEGIN and the terminal outcome command.",
      reason: "The exact command sequence and numeric state transition fit in one code block; atomicity's allowed-state relationship is already visualized in the prerequisite lesson.",
      text_alternative: "Every statement and both possible final states are stated in text.",
    },
    terms: [
      {
        term: "transaction block",
        first_learner_visible_use: "transaction-block exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence and code define it as SQL statements bounded by BEGIN and COMMIT or ROLLBACK.",
      },
      {
        term: "implicit transaction",
        first_learner_visible_use: "transaction-block exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as PostgreSQL's automatic one-statement transaction when no explicit BEGIN is issued.",
      },
    ],
  }),

  lesson({
    id: "postgresql-savepoints",
    title: "Partial Rollback with Savepoints",
    summary: "Place a savepoint and roll back to it so later work is discarded while earlier work remains available for final commit.",
    kpTitle: "ROLLBACK TO discards work after a savepoint without canceling the whole transaction",
    exposition: lines(
      "A **savepoint** marks a position inside a transaction block. `ROLLBACK TO name` discards database changes made after that savepoint while retaining earlier changes and keeping the transaction open. Later corrected work can then be performed and the block committed.",
      "",
      "```sql",
      "BEGIN;",
      "UPDATE accounts SET balance = balance - 25 WHERE name = 'A';",
      "SAVEPOINT destination_choice;",
      "UPDATE accounts SET balance = balance + 25 WHERE name = 'B';",
      "ROLLBACK TO destination_choice;",
      "UPDATE accounts SET balance = balance + 25 WHERE name = 'C';",
      "COMMIT;",
      "```",
      "",
      "The debit before the savepoint remains; the mistaken credit after it is discarded; the corrected credit can commit. A savepoint remains defined after `ROLLBACK TO` and can be used again. `RELEASE SAVEPOINT` frees a savepoint that is no longer needed. Rolling back to or releasing an earlier savepoint automatically releases savepoints created after it. `ROLLBACK TO` can also regain control after an error aborts the current transaction block, short of canceling the whole block."
    ),
    examples: [
      lines(
        "Starting state A=100, B=50, C=30 follows the shown sequence. A becomes 75 before the savepoint. B briefly becomes 75, then ROLLBACK TO removes that credit, restoring B=50 while A remains 75. C becomes 55 and COMMIT yields A=75, B=50, C=55."
      ),
      lines(
        "Savepoints `s1` then `s2` are created. Rolling back to `s1` discards changes after s1 and automatically releases later savepoint s2. The transaction remains open with s1 still defined until it is released or the transaction ends."
      ),
    ],
    problems: [
      written(
        "trace-state",
        "Initial X=10, Y=20, Z=30. A block sets X=11, creates savepoint `s`, sets Y=22, rolls back to `s`, sets Z=33, then commits. State final X, Y, Z.",
        "The answer must keep X=11 from before the savepoint, discard Y=22 back to 20, keep Z=33 after the rollback, and identify COMMIT as preserving that corrected state.",
        "Final X=11, Y=20, Z=33. The rollback to s discarded only Y's post-savepoint change; X preceded s and Z was changed after control returned, then committed."
      ),
      multipleChoice(
        "scope",
        "A transaction performs change A, creates savepoint s, then performs change B. What does `ROLLBACK TO s` do?",
        ["Discards A and keeps B", "Keeps A and discards B", "Commits A and B immediately", "Ends every database session"],
        1,
        "The savepoint boundary retains earlier work A and discards changes after it, including B."
      ),
      written(
        "construct-correction",
        "Write an ordered transaction fragment that updates order O5 status to `processing`, creates savepoint `before_address`, updates its address to `wrong`, rolls back that address update, then sets the address to `correct` and commits.",
        "The answer must order BEGIN, the status update, SAVEPOINT, wrong address update, ROLLBACK TO, corrected address update, and COMMIT. Harmless savepoint naming variation is accepted if references match.",
        "```sql\nBEGIN;\nUPDATE orders SET status = 'processing' WHERE id = 'O5';\nSAVEPOINT before_address;\nUPDATE orders SET address = 'wrong' WHERE id = 'O5';\nROLLBACK TO before_address;\nUPDATE orders SET address = 'correct' WHERE id = 'O5';\nCOMMIT;\n```"
      ),
      multipleChoice(
        "later-savepoint",
        "Savepoints s1 then s2 exist. Which savepoint is automatically released when the transaction rolls back to s1?",
        ["s1 only", "s2 because it was defined after s1", "Neither can ever be released", "Every savepoint in other sessions"],
        1,
        "Rolling back to an earlier savepoint releases savepoints defined after it, while the target remains defined."
      ),
      written(
        "review-reuse",
        "During delayed review, a block rolls back to savepoint `draft`, makes another trial change, then decides that trial is also wrong. Under the tutorial rule, can it roll back to `draft` again, and what work is discarded?",
        "The answer must say yes because the target savepoint remains defined after ROLLBACK TO; the second rollback discards changes made after draft, including the new trial, while preserving earlier work.",
        "Yes. `draft` remains defined, so another `ROLLBACK TO draft` discards the new post-draft trial and retains changes from before draft.",
        true
      ),
      multipleChoice(
        "review-release",
        "During delayed review, when a savepoint will never be used again but the transaction should remain open, which operation lets PostgreSQL free its resources?",
        ["`COMMIT DATABASE`", "`RELEASE SAVEPOINT name`", "`DROP TRANSACTION`", "`SELECT SAVEPOINT`"],
        1,
        "RELEASE SAVEPOINT removes the no-longer-needed marker without ending the transaction.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-transaction-blocks"],
    tags: ["postgresql", "transaction", "savepoint"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.4 Transactions, savepoint paragraphs and example",
        source_atom: "SAVEPOINT marks an internal boundary; ROLLBACK TO discards later changes while keeping earlier work and the transaction open, the target remains reusable, RELEASE frees it, and later savepoints are released when an earlier one is rolled back to or released.",
        learner_action: "Trace or construct a fresh savepoint sequence, including retained or discarded changes and nested marker lifetime.",
      },
      {
        source_anchor: "PostgreSQL 18 §3.4 Transactions, final sentence",
        source_atom: "ROLLBACK TO is the way to regain control of an error-aborted transaction block without rolling back the entire transaction.",
        learner_action: "Choose partial recovery when a supplied error occurs after a valid savepoint.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.4 savepoint example",
      relationship: "A transaction timeline retains work before a marker, erases one later branch, then continues along a corrected branch to commit.",
      meaningful_visual: true,
      representation: "postgresql-savepoint-rollback-map attached to the first worked example",
      learner_action: "Trace each account value through the retained, erased, corrected, and committed segments.",
      text_alternative: "The complete SQL sequence and numeric state trace are supplied in text.",
    },
    terms: [
      {
        term: "savepoint",
        first_learner_visible_use: "savepoint exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as a marked position inside a transaction block and the next sentence defines rollback scope.",
      },
      {
        term: "aborted transaction block",
        first_learner_visible_use: "savepoint exposition, final sentence",
        classification: "defined-locally",
        definition_or_prerequisite: "It is described as a block PostgreSQL has put into an error state; the course assesses only the supplied recovery choice, not all error-state details.",
      },
    ],
  }),

  lesson({
    id: "postgresql-window-partitions",
    title: "Per-Row Calculations over Related Rows",
    summary: "Use `OVER (PARTITION BY ...)` to calculate a group value for each row without collapsing the rows.",
    kpTitle: "A window function reads related rows while preserving each current row",
    exposition: lines(
      "A **window function** calculates across rows related to the current row but does not collapse them into one output row. Each source row keeps its identity and receives a calculated value.",
      "",
      "```sql",
      "SELECT department, employee, salary,",
      "       avg(salary) OVER (PARTITION BY department) AS department_avg",
      "FROM salaries;",
      "```",
      "",
      "The required `OVER` clause distinguishes the call as a window calculation. `PARTITION BY department` splits rows into groups sharing a department; for each current row, the function reads rows in that same partition. If PARTITION BY is omitted, all rows form one partition.",
      "",
      "A non-window `GROUP BY department` average would produce one row per department. The window form repeats the department average beside every original employee row."
    ),
    examples: [
      lines(
        "Rows are `(A, Lia, 10)`, `(A, Mo, 20)`, and `(B, Nia, 9)`. `avg(salary) OVER (PARTITION BY department)` returns three output rows: Lia with 15, Mo with 15, and Nia with 9. The A rows remain separate while sharing their partition average."
      ),
      lines(
        "Values 2, 4, and 9 use `sum(value) OVER ()`. With no PARTITION BY, the single partition contains all three rows, so each row remains present and receives total 15."
      ),
    ],
    problems: [
      written(
        "calculate-partitions",
        "Rows `(east, A, 6)`, `(west, B, 8)`, `(east, C, 10)` represent `(region, item, score)`. List each item with `avg(score) OVER (PARTITION BY region)`.",
        "The answer must keep all three items, assign east average 8 to A and C, and west average 8 to B. Any output order is accepted.",
        "A gets 8, C gets 8, and B gets 8. A and C average `(6 + 10) / 2`; B is alone in west."
      ),
      written(
        "construct-window",
        "Write a query returning `team`, `player`, `points`, and each team's maximum points as `team_max` from table `scores` without collapsing player rows.",
        "The answer must use `max(points) OVER (PARTITION BY team) AS team_max` in the SELECT list and read from scores. A grouped result that removes player rows is not accepted.",
        "`SELECT team, player, points, max(points) OVER (PARTITION BY team) AS team_max FROM scores;`"
      ),
      multipleChoice(
        "row-count",
        "A table has five employee rows in two departments. How many rows does a SELECT with only `avg(salary) OVER (PARTITION BY department)` add to the original row fields, assuming no filter?",
        ["1", "2", "5", "10"],
        2,
        "Window calculation preserves one output row per source row, so all five employees remain."
      ),
      multipleChoice(
        "no-partition",
        "What does `sum(amount) OVER ()` use when no PARTITION BY is present?",
        ["A separate one-row partition for each row", "One partition containing all query rows", "No rows", "Only duplicate rows"],
        1,
        "Omitting PARTITION BY creates a single partition over all rows available to the window stage."
      ),
      written(
        "review-contrast",
        "During delayed review, four orders belong to two regions. Contrast the result shape of `SELECT region, avg(total) FROM orders GROUP BY region` with a SELECT that adds `avg(total) OVER (PARTITION BY region)` to every order row.",
        "The answer must state that GROUP BY produces two region rows, while the window form preserves four order rows and repeats each region average beside its member orders.",
        "GROUP BY collapses the orders to two rows, one per region. The window form keeps all four orders and places the appropriate region average on each order row."
        ,true
      ),
      multipleChoice(
        "review-over",
        "During delayed review, which syntax makes `avg(score)` a window call rather than an ordinary aggregate call?",
        ["`avg(score) DISTINCT`", "`avg(score) OVER (PARTITION BY group_id)`", "`avg WHERE score`", "`GROUP avg(score)`"],
        1,
        "The OVER clause directly following the function call identifies window processing and supplies its partitioning behavior.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-aggregate-reduction"],
    tags: ["postgresql", "sql", "window-function", "partition"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.5 Window Functions, opening example and OVER/PARTITION paragraphs",
        source_atom: "A window function calculates over rows related to the current row without collapsing row identity; OVER marks the call, PARTITION BY defines equal-key partitions, and omission creates one partition.",
        learner_action: "Calculate or construct a partitioned window result while preserving every supplied source row.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.5 opening window example",
      relationship: "Rows remain separate while each reads a shared aggregate value from its partition peers.",
      meaningful_visual: true,
      representation: "postgresql-window-partition-map attached to the first worked example",
      learner_action: "Group rows into partition lanes, calculate each lane's value, and attach it back to every row.",
      text_alternative: "The worked example enumerates each row, its partition membership, and attached average.",
    },
    terms: [
      {
        term: "window function",
        first_learner_visible_use: "window-partition exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as a calculation across related rows that preserves the current row.",
      },
      {
        term: "partition",
        first_learner_visible_use: "window-partition exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is defined as rows sharing values of the PARTITION BY expressions, with a no-partition boundary case.",
      },
      {
        term: "OVER clause",
        first_learner_visible_use: "window-partition exposition, paragraph 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The paragraph identifies OVER as the required marker and container for partition behavior.",
      },
    ],
  }),

  lesson({
    id: "postgresql-window-order",
    title: "Ranking Inside Window Partitions",
    summary: "Use window `ORDER BY` to assign row numbers within each partition while handling ties and output order explicitly.",
    kpTitle: "Window ORDER BY defines calculation order independently of display order",
    exposition: lines(
      "`ORDER BY` inside `OVER` controls the order used by a window function. For example, `row_number()` assigns sequential numbers within each partition in that order:",
      "",
      "```sql",
      "SELECT team, player, score,",
      "       row_number() OVER (",
      "           PARTITION BY team",
      "           ORDER BY score DESC",
      "       ) AS position",
      "FROM scores;",
      "```",
      "",
      "`row_number()` needs no argument because OVER supplies its behavior. With `DESC`, greater scores receive earlier numbers. If ordering values tie and no further key is present, the tied rows receive distinct row numbers in an unspecified order.",
      "",
      "Window ORDER BY need not match the query's final ORDER BY. One determines calculation order; the other determines how output rows are displayed."
    ),
    examples: [
      lines(
        "Team A has `(Jo, 9)`, `(Kay, 12)`, `(Lu, 7)`; team B has `(Mei, 8)`. `row_number() OVER (PARTITION BY team ORDER BY score DESC)` gives Kay 1, Jo 2, Lu 3, and Mei 1. Numbering restarts in team B."
      ),
      lines(
        "Two team-X players both score 10. With only `ORDER BY score DESC`, they receive positions 1 and 2, but SQL does not say which tied player gets which. Adding `player` as a second window key makes the tie order deterministic."
      ),
    ],
    problems: [
      written(
        "assign-ranks",
        "Rows are `(red, A, 4)`, `(red, B, 7)`, `(blue, C, 5)`, `(blue, D, 9)` for `(team, player, score)`. Assign `row_number()` within team by score descending.",
        "The answer must assign red B=1, A=2 and blue D=1, C=2. It must restart numbering for each team.",
        "Red: B is 1 and A is 2. Blue: D is 1 and C is 2."
      ),
      written(
        "construct-window-order",
        "Write a SELECT over `employees(department, employee_id, salary)` that returns those fields and `row_number()` within each department ordered by salary descending, then employee_id ascending to break salary ties.",
        "The answer must use `PARTITION BY department ORDER BY salary DESC, employee_id` inside OVER. A final output ORDER BY is optional because the prompt asks only for deterministic numbering.",
        "`SELECT department, employee_id, salary, row_number() OVER (PARTITION BY department ORDER BY salary DESC, employee_id) AS position FROM employees;`"
      ),
      multipleChoice(
        "tie-boundary",
        "Two rows in one partition have equal `score`, and the window ORDER BY contains only score. What is guaranteed for `row_number()`?",
        ["Both receive row number 1", "They receive distinct sequential numbers, but their mutual order is unspecified", "Neither receives a number", "They merge into one row"],
        1,
        "row_number assigns distinct sequence positions, while the absent tie-break key leaves which tied row comes first unspecified."
      ),
      multipleChoice(
        "window-vs-output",
        "A query numbers rows by salary descending inside OVER but has final `ORDER BY employee_id`. Which statement is correct?",
        ["Employee IDs determine the assigned row numbers", "Salary determines row numbers, while employee_id determines display order", "The two ORDER BY clauses cancel", "The query becomes an aggregate without rows"],
        1,
        "The window ORDER BY controls the calculation; the final query ORDER BY independently arranges displayed rows."
      ),
      written(
        "review-restart",
        "During delayed review, partitions north and south each contain three rows. Describe the row-number sequences produced by `row_number() OVER (PARTITION BY region ORDER BY value)` without needing the actual values.",
        "The answer must state that each partition independently receives 1, 2, 3 in its value order; numbering does not continue from north into south.",
        "North receives 1, 2, 3 in ascending value order, and south separately receives 1, 2, 3 in its own ascending value order."
        ,true
      ),
      multipleChoice(
        "review-desc",
        "During delayed review, one partition has scores 3, 8, and 5. Under `ORDER BY score DESC`, which score receives row_number 1?",
        ["3", "5", "8", "All three"],
        2,
        "Descending order puts the greatest score, 8, first in the partition.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-window-partitions", "postgresql-ordering"],
    tags: ["postgresql", "sql", "window-function", "row-number"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.5 Window Functions, window ORDER BY and row_number example",
        source_atom: "ORDER BY inside OVER controls window processing; row_number numbers each partition in that order, ties are unspecified without another key, and window order can differ from output order.",
        learner_action: "Assign or construct deterministic per-partition row numbers for a fresh data set and diagnose a tie or display-order misconception.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.5 row_number example",
      relationship: "Each partition has its own ordered sequence and numbering restarts at one; tied keys require another key for deterministic identity order.",
      meaningful_visual: false,
      representation: "Partition-labeled ordered row lists and formatted OVER code",
      learner_action: "Order rows inside each partition, then assign consecutive numbers independently.",
      reason: "The exact ranking keys and resulting short sequences are clearer as labeled lists; the partition structure itself is already visualized in the prerequisite lesson.",
      text_alternative: "Every assigned position is written out.",
    },
    terms: [
      {
        term: "row_number",
        first_learner_visible_use: "window-order exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as assigning sequential numbers within each partition in window order.",
      },
      {
        term: "DESC",
        first_learner_visible_use: "window-order SQL block",
        classification: "defined-locally",
        definition_or_prerequisite: "The paragraph after the code defines it operationally as greater scores receiving earlier positions.",
      },
    ],
  }),

  lesson({
    id: "postgresql-window-frame",
    title: "Default Window Frames",
    summary: "Compute a window aggregate from the default frame, including peer rows tied with the current ordering value.",
    kpTitle: "The default ordered frame runs from partition start through the current row's peers",
    exposition: lines(
      "A window **partition** names all rows related to the current row. A window **frame** is the subset of that partition used by frame-sensitive functions for the current row.",
      "",
      "Under the tutorial's default behavior:",
      "",
      "- with no window ORDER BY, the frame is the entire partition;",
      "- with window ORDER BY, the frame runs from the partition start through the current row **plus every following peer tied with it on the ORDER BY values**.",
      "",
      "Thus `sum(value) OVER (ORDER BY value)` behaves like a running sum by ordered value, but tied values share the same completed peer-inclusive sum. Other explicit frame specifications exist, but they are outside this tutorial."
    ),
    examples: [
      lines(
        "Ordered values are 2, 5, 5, 9. The default running sums are 2, 12, 12, 21. At the first 5 row, the frame includes both peer rows whose ORDER BY value is 5, so both 5 rows receive 2 + 5 + 5 = 12."
      ),
      lines(
        "Values are 3, 6, 1 and the call is `sum(value) OVER ()`. With no window ORDER BY and no PARTITION BY, all rows share one partition and each frame is the entire set, so every output row receives total 10."
      ),
    ],
    problems: [
      written(
        "calculate-running",
        "Values in window order are 1, 4, 4, 7. Calculate `sum(value) OVER (ORDER BY value)` under the tutorial's default peer-inclusive frame for each row.",
        "The answer must give 1, 9, 9, 16. It must include both tied 4 rows in the frame for each 4 peer.",
        "The sums are 1, 9, 9, and 16. Both 4 rows are peers, so each 4 row's frame totals 1 + 4 + 4 = 9."
      ),
      multipleChoice(
        "no-order-frame",
        "A partition contains values 2, 8, and 10, and the call is `sum(value) OVER (PARTITION BY group_id)` with no window ORDER BY. What sum appears on each row in that partition?",
        ["2", "10", "20", "A different unspecified value"],
        2,
        "Without window ORDER BY, the default frame is the whole partition, whose total is 20."
      ),
      written(
        "peer-boundary",
        "Ordered salaries are 30, 40, 40, 40, and 60. What cumulative sum does the first 40 row receive under default `sum(salary) OVER (ORDER BY salary)`, and why?",
        "The answer must give 150 and explain that the frame includes 30 plus all three peer rows equal to 40, not only the physically first 40.",
        "It receives 150: `30 + 40 + 40 + 40`. All three 40 rows are peers under the ORDER BY value and belong to the same default frame endpoint."
      ),
      multipleChoice(
        "partition-vs-frame",
        "Which statement correctly distinguishes a partition from a frame?",
        ["They are always unrelated tables", "A partition is the related-row set; a frame is the current row's used subset of that partition", "A frame deletes rows permanently", "A partition is only the current row"],
        1,
        "The frame is evaluated within the partition and can be smaller when ordered default behavior applies."
      ),
      written(
        "review-two-partitions",
        "During delayed review, partition A has ordered values 2, 2, 5 and partition B has ordered values 1, 3. Calculate default running sums for every row within its own partition.",
        "The answer must give A: 4, 4, 9 and B: 1, 4, restarting sums per partition and treating A's tied 2 values as peers.",
        "Partition A gets 4, 4, 9. Partition B gets 1, 4. Each partition starts separately, and both A values 2 share the peer-inclusive sum 4."
        ,true
      ),
      multipleChoice(
        "review-peer-result",
        "During delayed review, ordered values are 5, 5, 8. Which default running-sum outputs belong to the two 5 rows?",
        ["5 and 10", "10 and 10", "5 and 5", "18 and 18"],
        1,
        "Both tied 5 rows are peers in the default ordered frame endpoint, so each sees their combined sum 10.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-window-order"],
    tags: ["postgresql", "sql", "window-function", "frame"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.5 Window Functions, frame-default paragraphs and sum examples",
        source_atom: "A frame is the current row's working subset of its partition; without window ORDER BY it is the whole partition, while the default ordered frame runs from the partition start through all peers equal to the current ORDER BY value.",
        learner_action: "Calculate a fresh whole-partition or peer-inclusive ordered window sum and explain the tied-value boundary.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.5 ordered running-sum example",
      relationship: "A moving frame endpoint advances by peer groups rather than by individual tied rows.",
      meaningful_visual: true,
      representation: "postgresql-window-frame-map attached to the first worked example",
      learner_action: "Move the frame boundary across ordered values and keep tied peers inside the same endpoint.",
      text_alternative: "The worked example lists ordered values, each frame total, and the peer rule in prose.",
    },
    terms: [
      {
        term: "window frame",
        first_learner_visible_use: "window-frame exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is defined as the subset of a partition used for the current row's frame-sensitive calculation.",
      },
      {
        term: "peer",
        first_learner_visible_use: "window-frame exposition, bullet 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The bullet defines peers as rows tied on the window ORDER BY values.",
      },
    ],
  }),

  lesson({
    id: "postgresql-window-phase",
    title: "Filtering Window Results",
    summary: "Place a window call after row/group filtering and use an outer query when its calculated result must itself be filtered.",
    kpTitle: "Window results require a later filtering stage",
    exposition: lines(
      "Window functions operate on the query's **virtual table**: rows produced by FROM after the same query level's WHERE, GROUP BY, and HAVING have done their work. A row removed by WHERE is invisible to every window function at that level.",
      "",
      "Window functions logically execute after non-window aggregates. They are permitted in the SELECT list and query ORDER BY, not directly in WHERE, GROUP BY, or HAVING. An aggregate result can be an argument to a later window call, but a window result cannot feed an earlier same-level aggregate.",
      "",
      "To filter by a window result, compute it in a subquery and filter its named column outside:",
      "",
      "```sql",
      "SELECT department, employee, salary",
      "FROM (",
      "    SELECT department, employee, salary,",
      "           row_number() OVER (",
      "               PARTITION BY department",
      "               ORDER BY salary DESC, employee",
      "           ) AS position",
      "    FROM salaries",
      ") AS ranked",
      "WHERE position <= 2;",
      "```"
    ),
    examples: [
      lines(
        "Rows A=5, B=9, C=12 are filtered by `WHERE value >= 9` before `sum(value) OVER ()`. The virtual table contains B and C only, so both remaining rows receive window total 21; the removed value 5 is not seen."
      ),
      lines(
        "A per-team row_number is named `position` in an inner SELECT. The outer `WHERE position = 1` can then keep each team's top row because the window value already exists at the outer level. Putting `row_number()` directly in the inner WHERE would ask an earlier stage to use a later value."
      ),
    ],
    problems: [
      written(
        "trace-filter-input",
        "Values are 2, 6, and 10. A query has `WHERE value > 3` and selects `sum(value) OVER ()`. State the virtual-table rows and the window result attached to each.",
        "The answer must remove 2 before the window stage, retain 6 and 10, and attach total 16 to both remaining rows.",
        "The virtual table contains 6 and 10. The window sum is 16, so each of those two output rows receives 16."
      ),
      multipleChoice(
        "allowed-location",
        "At one query level, where may a window function call appear according to the tutorial?",
        ["Only in WHERE", "In the SELECT list or query ORDER BY", "Only in GROUP BY", "Inside CREATE TABLE column types"],
        1,
        "Window calls are allowed in SELECT and ORDER BY because those stages occur after the earlier filters and grouping."
      ),
      written(
        "construct-top-one",
        "Write a query that returns one highest-scoring `player` per `team` from `scores(team, player, score)`. Compute `row_number()` by score descending and player ascending in a subquery, then filter outer `position = 1`.",
        "The answer must calculate the supplied deterministic row_number in an inner SELECT and apply `WHERE position = 1` in an outer SELECT. Equivalent subquery alias names are accepted.",
        "```sql\nSELECT team, player, score\nFROM (\n    SELECT team, player, score,\n           row_number() OVER (PARTITION BY team ORDER BY score DESC, player) AS position\n    FROM scores\n) AS ranked\nWHERE position = 1;\n```"
      ),
      multipleChoice(
        "execution-direction",
        "Which nesting direction matches the tutorial's logical order?",
        ["Use a completed aggregate value as an argument to a later window call", "Use a window value inside an earlier same-level WHERE", "Use a window call as a CREATE DATABASE name", "Use HAVING before FROM"],
        0,
        "Non-window aggregates execute before window functions, so a completed aggregate can feed a later window call; the reverse same-level direction is invalid."
      ),
      written(
        "review-having-input",
        "During delayed review, a grouped query removes group west with HAVING before calculating a window rank over the group result rows. Explain whether west participates in that window rank.",
        "The answer must say no: HAVING removes west before the virtual table reaches the window stage, so only surviving group rows are ranked.",
        "West does not participate. HAVING filters group result rows before window functions operate on the virtual table."
        ,true
      ),
      multipleChoice(
        "review-direct-where",
        "During delayed review, why must a top-two-per-group query wrap `row_number()` in a subquery before filtering `position <= 2`?",
        ["The outer query makes row_number run before FROM", "The inner query creates the window value, which the later outer WHERE can then use", "Subqueries automatically sort source tables", "WHERE can never compare numbers"],
        1,
        "The inner SELECT completes the later-stage window calculation; position is then an ordinary input column for the outer WHERE.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-window-order", "postgresql-aggregate-filter-stages"],
    tags: ["postgresql", "sql", "window-function", "query-phase"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.5 Window Functions, virtual-table and placement paragraphs",
        source_atom: "Window functions see the FROM result after WHERE/GROUP BY/HAVING, execute after ordinary aggregates, and may appear only in SELECT or ORDER BY at that query level; aggregate-to-window nesting is valid but the reverse is not.",
        learner_action: "Trace which fresh rows reach a window calculation and diagnose an invalid same-level placement or dependency direction.",
      },
      {
        source_anchor: "PostgreSQL 18 §3.5 Window Functions, top-two subselect example",
        source_atom: "Filtering or grouping by a completed window result requires a subselect so an outer query receives the window value as an input column.",
        learner_action: "Construct a fresh top-N-per-group query with an inner window calculation and outer row filter.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.5 logical-phase and subselect discussion",
      relationship: "Rows flow through source filters and grouping before the window stage; an outer query creates a later filter stage for window outputs.",
      meaningful_visual: true,
      representation: "postgresql-window-phase-map attached to the first worked example",
      learner_action: "Trace a row through WHERE, the window calculation, and an optional outer WHERE without reversing stage order.",
      text_alternative: "The exposition states the ordered stages and the example lists the virtual table and attached results.",
    },
    terms: [
      {
        term: "virtual table",
        first_learner_visible_use: "window-phase exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as the rows produced after FROM and the same-level WHERE, GROUP BY, and HAVING stages.",
      },
    ],
  }),

  lesson({
    id: "postgresql-named-window",
    title: "Reusable Window Specifications",
    summary: "Name one partition-and-order specification in `WINDOW` and reuse it consistently across multiple window calls.",
    kpTitle: "A WINDOW clause gives repeated OVER behavior one shared name",
    exposition: lines(
      "When several window functions need the same partition and order, repeating the full OVER specification is duplicative and can drift. A `WINDOW` clause names the behavior once:",
      "",
      "```sql",
      "SELECT employee,",
      "       sum(salary) OVER pay_order,",
      "       avg(salary) OVER pay_order",
      "FROM salaries",
      "WINDOW pay_order AS (",
      "    PARTITION BY department",
      "    ORDER BY salary DESC",
      ");",
      "```",
      "",
      "`OVER pay_order` refers to the named specification; it does not name a table or materialized result. Both calls use the same partitioning, ordering, and default-frame implications. Name separate windows when behavior should differ."
    ),
    examples: [
      lines(
        "A report needs both `sum(points)` and `avg(points)` partitioned by league and ordered by round. Defining `WINDOW league_round AS (PARTITION BY league ORDER BY round)` makes both `OVER league_round` calls share exactly that behavior."
      ),
      lines(
        "One calculation ranks within department by salary, while another totals the whole company with no partition. Reusing one named window would incorrectly force shared behavior; define two specifications or keep the distinct OVER clauses."
      ),
    ],
    problems: [
      written(
        "construct-named",
        "Write a query over `sales(region, sold_on, amount)` that returns amount plus both `sum(amount)` and `avg(amount)` using named window `region_time`, partitioned by region and ordered by sold_on.",
        "The answer must reference `OVER region_time` in both calls and define `WINDOW region_time AS (PARTITION BY region ORDER BY sold_on)`. Equivalent select aliases and formatting are accepted.",
        "```sql\nSELECT amount,\n       sum(amount) OVER region_time,\n       avg(amount) OVER region_time\nFROM sales\nWINDOW region_time AS (PARTITION BY region ORDER BY sold_on);\n```"
      ),
      multipleChoice(
        "name-meaning",
        "In `sum(value) OVER w ... WINDOW w AS (PARTITION BY team)`, what is `w`?",
        ["A table containing sums", "A name for the window specification", "A WHERE condition", "A database role"],
        1,
        "The WINDOW clause binds w to a reusable partition/order specification referenced by OVER."
      ),
      written(
        "diagnose-drift",
        "Two repeated OVER clauses are intended to match, but one says `ORDER BY created_on` and the other says `ORDER BY updated_on`. Explain how a named window can expose and prevent this drift.",
        "The answer must propose one named WINDOW specification with the intended order and reference it from both calls, noting that one shared definition prevents the two clauses from silently diverging.",
        "Choose the intended key, for example `WINDOW event_order AS (ORDER BY created_on)`, and use `OVER event_order` in both calls. Then both calculations draw behavior from one definition instead of two drifting copies."
      ),
      multipleChoice(
        "different-behavior",
        "One window must partition by department; another must use all rows. Should both necessarily use the same named window?",
        ["Yes, every query permits only one window", "No, their partition behavior differs and should use separate specifications", "Yes, WINDOW removes partitions", "No, because window functions cannot share names"],
        1,
        "A named window should be reused only for intentionally shared behavior; these two calls require different partitions."
      ),
      multipleChoice(
        "review-reference",
        "During delayed review, which expression correctly references a named specification `chronology`?",
        ["`avg(value) OVER chronology`", "`avg(value) FROM chronology()`", "`WINDOW avg(value)`", "`WHERE OVER chronology`"],
        0,
        "A window function references a named specification by placing its name after OVER.",
        true
      ),
      written(
        "review-frame-effect",
        "During delayed review, named window `w` is `(PARTITION BY group_id ORDER BY value)`. Two functions use `OVER w`. State which window behaviors they necessarily share under the tutorial defaults.",
        "The answer must name shared group_id partitions, value ordering, and the resulting default ordered-frame/peer behavior. It need not calculate without data.",
        "Both calls split rows by group_id, process each partition by value, and use the default frame that runs through the current value's peer group."
        ,true
      ),
    ],
    keyPrerequisites: ["postgresql-window-order", "postgresql-window-frame"],
    tags: ["postgresql", "sql", "window-function", "window-clause"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.5 Window Functions, final WINDOW-clause paragraph",
        source_atom: "A WINDOW clause names shared partition/order behavior so multiple functions can reference one OVER specification instead of duplicating error-prone text.",
        learner_action: "Construct or audit multiple fresh window calls for correct reuse of one named specification.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.5 WINDOW-clause example",
      relationship: "Several function calls point to one exact partition/order specification.",
      meaningful_visual: false,
      representation: "A single formatted SQL block with repeated `OVER name` tokens aligned above one WINDOW definition",
      learner_action: "Trace each name reference to the one shared definition and compare intended behavior.",
      reason: "The exact reuse is visually apparent in the aligned code, and a connector diagram would duplicate a two-reference mapping.",
      text_alternative: "Every reference and the shared specification are selectable text.",
    },
    terms: [
      {
        term: "WINDOW clause",
        first_learner_visible_use: "named-window exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "It is defined as naming one reusable window behavior, followed by a complete two-call example.",
      },
      {
        term: "window specification",
        first_learner_visible_use: "named-window exposition, sentence 1",
        classification: "covered-by-prerequisite",
        definition_or_prerequisite: "postgresql-window-partitions-core and postgresql-window-order-core teach the partition/order behavior enclosed by OVER; this lesson names that combination.",
      },
    ],
  }),

  lesson({
    id: "postgresql-inheritance",
    title: "Inherited Table Structure",
    summary: "Derive a child table's complete column shape from its parent columns plus its own declared columns.",
    kpTitle: "INHERITS gives each child row the parent columns plus child-specific columns",
    exposition: lines(
      "PostgreSQL table **inheritance** models an ‘is also’ relationship. If every capital is also a city, the child table `capitals` can inherit the shared city fields and add a state code:",
      "",
      "```sql",
      "CREATE TABLE cities (",
      "    name text,",
      "    population real,",
      "    elevation int",
      ");",
      "",
      "CREATE TABLE capitals (",
      "    state char(2)",
      ") INHERITS (cities);",
      "```",
      "",
      "A capitals row therefore has `name`, `population`, and `elevation` from cities plus its own `state`. PostgreSQL permits a table to inherit from zero or more parents. The tutorial's earlier alternative—separate capital and non-capital tables combined by a view—can answer queries but makes updates awkward; inheritance stores the shared structure in the parent relationship."
    ),
    examples: [
      lines(
        "Parent `assets` has `(asset_id int, value real)`. Child `vehicles` declares `(plate text) INHERITS (assets)`. A vehicles row has three fields: inherited asset_id and value, then child-specific plate. The child does not need to redeclare the shared fields."
      ),
      lines(
        "Parent `people` has name; parent `licensed` has license_no. A child that inherits from both has both inherited columns plus any columns it declares itself, subject to PostgreSQL's detailed rules beyond this tutorial. The key structural move is union of parent-provided roles into the child shape."
      ),
    ],
    problems: [
      written(
        "derive-shape",
        "Parent table `places` has columns `(name text, elevation int)`. Child table `parks` declares `(area real) INHERITS (places)`. List the complete columns available in a parks row and identify their source.",
        "The answer must list name and elevation as inherited from places and area as declared by parks. Column ordering details beyond the supplied parent-then-child presentation are not assessed.",
        "A parks row has name and elevation from places, plus area declared by parks."
      ),
      written(
        "construct-child",
        "Parent table `documents` already defines `title text` and `created_on date`. Write a child definition for `contracts` that adds `party text` and inherits from documents.",
        "The answer must create contracts with party text and `INHERITS (documents)`. It must not redundantly require title and created_on in the child declaration.",
        "`CREATE TABLE contracts (party text) INHERITS (documents);`"
      ),
      multipleChoice(
        "is-also",
        "Which design statement best fits a child `capitals INHERITS (cities)`?",
        ["A capital is also represented with the city columns", "A city must always be a capital", "The two tables have no structural relationship", "capitals is a database cluster"],
        0,
        "The child represents a specialized subset whose rows carry the parent's city structure plus child fields."
      ),
      multipleChoice(
        "avoid-redeclare",
        "Parent `items` has `id int`; child `books` adds `isbn text` with INHERITS. Which complete logical child shape follows?",
        ["isbn only", "id only", "id and isbn", "no columns"],
        2,
        "The child receives inherited id plus its own isbn column."
      ),
      written(
        "review-multiple-parents",
        "During delayed review, parent A contributes `a_code text`, parent B contributes `b_code text`, and child C declares `note text` while inheriting from both. List the three column roles C must expose under the tutorial's structural model.",
        "The answer must include a_code from A, b_code from B, and note from C. Detailed conflict-resolution rules not supplied by the prompt are outside grading.",
        "C exposes inherited a_code, inherited b_code, and its own note."
        ,true
      ),
      multipleChoice(
        "review-view-alternative",
        "During delayed review, what drawback does the tutorial identify in modeling capitals and non-capitals as separate tables combined by a UNION view?",
        ["It cannot be queried at all", "It becomes awkward when rows must be updated across the split design", "It forces every value to be null", "It creates no columns"],
        1,
        "The source says the view-based split works for querying but becomes ugly for updates, motivating inherited shared structure.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-table-definition"],
    tags: ["postgresql", "sql", "inheritance", "postgresql-extension"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.6 Inheritance, opening design alternatives and INHERITS definition",
        source_atom: "PostgreSQL inheritance represents a child as a specialized parent table, gives child rows all parent columns plus child-specific columns, supports zero or more parents, and avoids an update-awkward separate-table/UNION-view design.",
        learner_action: "Derive or construct a fresh inherited child schema from supplied parent and child fields.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.6 capitals/cities example",
      relationship: "A child table receives every parent column and extends the row shape with its own columns.",
      meaningful_visual: true,
      representation: "postgresql-inheritance-structure-map attached to the first worked example",
      learner_action: "Follow inherited-column arrows from the parent box into the complete child-row shape.",
      text_alternative: "The code and worked example list every parent and child field explicitly.",
    },
    terms: [
      {
        term: "table inheritance",
        first_learner_visible_use: "inheritance exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "It is defined as an is-also relationship in which a child receives parent fields and adds specialized fields.",
      },
      {
        term: "INHERITS",
        first_learner_visible_use: "inheritance SQL block",
        classification: "defined-locally",
        definition_or_prerequisite: "The following paragraph explains the resulting parent-plus-child row structure.",
      },
      {
        term: "text type",
        first_learner_visible_use: "inheritance SQL block",
        classification: "defined-locally",
        definition_or_prerequisite: "Problems supply it as a character-string field; source describes PostgreSQL text as variable-length character strings.",
      },
    ],
  }),

  lesson({
    id: "postgresql-inheritance-scope",
    title: "Parent-Table Query Scope",
    summary: "Predict whether a parent-table command includes descendant rows or only the directly stored parent rows.",
    kpTitle: "A parent reference includes descendants unless ONLY restricts it",
    exposition: lines(
      "By default, a PostgreSQL command naming a parent table includes rows from that table and its descendant tables. `ONLY` narrows the reference to rows stored directly in the named table.",
      "",
      "```sql",
      "SELECT name, elevation",
      "FROM cities",
      "WHERE elevation > 500;      -- cities plus capitals descendants",
      "",
      "SELECT name, elevation",
      "FROM ONLY cities",
      "WHERE elevation > 500;      -- direct cities rows only",
      "```",
      "",
      "The tutorial says this `ONLY` notation is supported by `SELECT`, `UPDATE`, and `DELETE`. Therefore scope affects both reading and data change: omitting ONLY from a parent-targeted update or deletion can include matching descendant rows."
    ),
    examples: [
      lines(
        "Parent `places` directly stores Ridge and child `parks` stores Mesa Park. Both exceed elevation 500. `FROM places` returns both rows; `FROM ONLY places` returns Ridge only because Mesa Park is stored in the descendant table."
      ),
      lines(
        "`UPDATE records SET archived = 'yes' WHERE year < 2000` names an inheritance parent and can reach matching child rows. Adding `UPDATE ONLY records ...` restricts the change to rows directly in records."
      ),
    ],
    problems: [
      multipleChoice(
        "default-read",
        "Parent `animals` has direct row A1; child `birds` has B1. With no filter, what does `SELECT id FROM animals` include by default?",
        ["A1 only", "B1 only", "A1 and B1", "Neither row"],
        2,
        "A parent reference includes the named table and descendant rows unless ONLY is present."
      ),
      written(
        "only-read",
        "Parent `assets` directly stores IDs X and Y; child `vehicles` stores V. Write a query returning IDs only from rows directly stored in assets, excluding descendants.",
        "The answer must use `FROM ONLY assets` and select id. Equivalent formatting and keyword case are accepted.",
        "`SELECT id FROM ONLY assets;`"
      ),
      multipleChoice(
        "update-scope",
        "An UPDATE names inheritance parent `documents` without ONLY. Which rows are potentially in scope before WHERE is evaluated?",
        ["Only child rows", "Only direct documents rows", "Direct documents rows plus descendant-table rows", "No rows because UPDATE cannot use inheritance"],
        2,
        "The default parent reference includes descendant rows for UPDATE as well as SELECT and DELETE."
      ),
      written(
        "delete-safety",
        "A deletion must affect direct rows of parent table `logs` but never inherited rows in child `audit_logs`. Write the table-reference portion and a full example using supplied condition `expired = 'yes'`.",
        "The answer must use `DELETE FROM ONLY logs WHERE expired = 'yes';`. It must not rely on the WHERE condition alone to exclude child rows.",
        "`DELETE FROM ONLY logs WHERE expired = 'yes';`"
      ),
      written(
        "review-result",
        "During delayed review, parent `places` has direct rows P1 elevation 400 and P2 elevation 700; child `capitals` has C1 elevation 900. List results for `FROM places WHERE elevation > 500` and for `FROM ONLY places WHERE elevation > 500`.",
        "The answer must give default parent scope P2 and C1, and ONLY scope P2. Output order is unrestricted.",
        "Default `FROM places` returns P2 and C1. `FROM ONLY places` returns P2 only."
        ,true
      ),
      multipleChoice(
        "review-notation",
        "During delayed review, where is `ONLY` placed to restrict a SELECT to direct parent rows?",
        ["`SELECT ONLY column FROM parent`", "`FROM ONLY parent`", "`WHERE ONLY parent`", "`ORDER BY ONLY`"],
        1,
        "The tutorial notation places ONLY directly before the parent table name in the FROM reference.",
        true
      ),
    ],
    keyPrerequisites: ["postgresql-inheritance", "postgresql-select-list"],
    tags: ["postgresql", "sql", "inheritance", "only"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.6 Inheritance, cities/ONLY query examples",
        source_atom: "A command naming an inheritance parent includes descendant rows by default, while ONLY restricts it to rows directly in the parent; SELECT, UPDATE, and DELETE support the notation.",
        learner_action: "Predict or construct a fresh read/update/delete scope with and without ONLY.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.6 default and ONLY queries",
      relationship: "A parent-table reference expands down the inheritance hierarchy unless an ONLY boundary stops traversal.",
      meaningful_visual: false,
      representation: "The prerequisite inheritance diagram paired with side-by-side default and ONLY SQL blocks",
      learner_action: "Mark direct and descendant rows, then apply the presence or absence of ONLY.",
      reason: "The structural hierarchy is already visualized in the prerequisite; this lesson's new evidence is one exact keyword placement best compared in code.",
      text_alternative: "Both scopes and their result rows are listed in prose.",
    },
    terms: [
      {
        term: "descendant table",
        first_learner_visible_use: "inheritance-scope exposition, sentence 1",
        classification: "covered-by-prerequisite",
        definition_or_prerequisite: "postgresql-inheritance-core defines the parent/child hierarchy; descendant means a child or lower table in that hierarchy.",
      },
      {
        term: "ONLY",
        first_learner_visible_use: "inheritance-scope exposition, sentence 2",
        classification: "defined-locally",
        definition_or_prerequisite: "The sentence defines it as restricting a parent reference to directly stored rows, followed by contrasting code.",
      },
    ],
  }),

  lesson({
    id: "postgresql-inheritance-limitations",
    title: "Inheritance Constraint Limits",
    summary: "Reject a design that assumes unique or foreign-key constraints automatically integrate across a PostgreSQL inheritance hierarchy.",
    kpTitle: "Inheritance is not integrated with unique constraints or foreign keys",
    exposition: lines(
      "The tutorial gives an important design boundary: PostgreSQL inheritance is not integrated with unique constraints or foreign keys. That limitation reduces where inheritance is a safe fit.",
      "",
      "Do not infer that a uniqueness rule declared on a parent automatically provides one global uniqueness guarantee across every child, or that a foreign key aimed at an inheritance hierarchy automatically treats all descendant rows as interchangeable reference targets. The detailed behavior and alternatives belong to the fuller PostgreSQL inheritance documentation, not this introduction.",
      "",
      "Use the boundary conservatively: when correctness depends on cross-hierarchy uniqueness or referential integrity, do not approve the design from inheritance syntax alone. Require a separately verified constraint design."
    ),
    examples: [
      lines(
        "A design puts customer IDs in parent `people` and additional customer rows in child tables, then assumes one parent UNIQUE declaration prevents every duplicate ID across the entire hierarchy. The tutorial's limitation means that assumption is unsupported; the team must verify a different constraint design before relying on global uniqueness."
      ),
      lines(
        "An orders foreign key is intended to reference IDs stored across parent `accounts` and its children. Inheritance alone does not establish that integrated foreign-key target. The design needs an explicitly verified referential structure rather than an inference from parent/child query scope."
      ),
    ],
    problems: [
      multipleChoice(
        "reject-unique-claim",
        "A proposal says, ‘A UNIQUE constraint on inheritance parent `assets` automatically guarantees no duplicate asset code in any child.’ Which review matches the tutorial boundary?",
        ["Approve; inheritance integrates every unique constraint globally", "Reject the automatic claim and require a verified constraint design", "Approve only because the parent has text columns", "Replace UNIQUE with ORDER BY"],
        1,
        "The source explicitly warns that inheritance is not integrated with unique constraints, so the global guarantee cannot be inferred."
      ),
      written(
        "foreign-key-review",
        "A child-table hierarchy stores valid destination IDs. Another table's foreign key is declared only against the parent, and the team assumes every descendant row is automatically a valid target. Evaluate the assumption from the tutorial and state the required next step.",
        "The answer must say the automatic integration assumption is unsupported and require consultation/verification of a concrete referential design; it must not invent detailed behavior beyond the source.",
        "The tutorial says inheritance is not integrated with foreign keys, so the parent declaration alone does not justify the descendant-target assumption. Verify a specific alternative constraint design in the full documentation before relying on it."
      ),
      multipleChoice(
        "scope-vs-constraint",
        "A SELECT from a parent includes child rows. Does that query-scope behavior prove parent uniqueness is enforced globally across children?",
        ["Yes, reading scope and constraint scope are identical", "No, query inclusion does not override the stated constraint-integration limitation", "Yes, but only without WHERE", "No, because inheritance has no rows"],
        1,
        "Default read scope and constraint enforcement are different concerns; the source explicitly limits the latter."
      ),
      written(
        "safe-decision",
        "A catalog requires one globally unique SKU and reliable foreign-key references. A proposed design uses inherited product tables and cites only `INHERITS` as proof of both guarantees. Write a concise design-review decision grounded in the tutorial.",
        "The answer must withhold approval because INHERITS alone does not prove either cross-hierarchy guarantee and call for an independently verified schema/constraint approach. It need not prescribe one specific alternative.",
        "Do not approve the guarantees from INHERITS alone. The tutorial warns that inheritance is not integrated with unique constraints or foreign keys, so the schema needs a separately verified way to enforce one SKU namespace and reference target."
      ),
      multipleChoice(
        "review-valid-use",
        "During delayed review, which claim remains supported despite the constraint limitation?",
        ["A child inherits the parent's columns", "A parent UNIQUE always spans every child", "Every foreign key automatically finds descendant rows", "Inheritance removes the need for constraints"],
        0,
        "The structural column inheritance is taught directly; the unsupported claims are exactly the warned constraint integrations.",
        true
      ),
      written(
        "review-uncertainty",
        "During delayed review, a reviewer is asked for exact edge-case behavior of foreign keys across a complex inheritance tree, but only this tutorial is in scope. State the honest response boundary.",
        "The answer must report the tutorial's non-integration warning, avoid inventing detailed semantics, and direct the exact decision to the fuller inheritance/constraint documentation or an explicit test.",
        "This tutorial establishes only that inheritance is not integrated with foreign keys, so it cannot support an exact edge-case guarantee. Consult the full inheritance documentation and verify the proposed schema rather than infer behavior."
        ,true
      ),
    ],
    keyPrerequisites: ["postgresql-inheritance", "postgresql-foreign-key"],
    tags: ["postgresql", "sql", "inheritance", "constraints", "design-boundary"],
    sources: [
      {
        source_anchor: "PostgreSQL 18 §3.6 Inheritance, final note",
        source_atom: "Inheritance is not integrated with unique constraints or foreign keys, which limits its usefulness and requires fuller documentation for detailed designs.",
        learner_action: "Reject a fresh design claim that infers cross-hierarchy uniqueness or referential integrity from INHERITS alone.",
      },
    ],
    representation: {
      source_anchor: "PostgreSQL 18 §3.6 final note",
      relationship: "Structural inheritance and query expansion do not imply integrated constraint enforcement.",
      meaningful_visual: false,
      representation: "A claim/evidence/decision comparison in structured prose",
      learner_action: "Separate supported structural claims from unsupported constraint guarantees.",
      reason: "The source supplies a caution rather than detailed mechanics; a diagram could falsely imply behavior beyond scope, so an explicit decision boundary is more accurate.",
      text_alternative: "The limitation and review action are fully stated in text.",
    },
    terms: [
      {
        term: "unique constraint",
        first_learner_visible_use: "inheritance-limit exposition, sentence 1",
        classification: "defined-locally",
        definition_or_prerequisite: "Examples gloss the intended claim as preventing duplicate identifiers; detailed UNIQUE semantics are not assessed beyond the supplied boundary.",
      },
      {
        term: "foreign key",
        first_learner_visible_use: "inheritance-limit exposition, sentence 1",
        classification: "covered-by-prerequisite",
        definition_or_prerequisite: "postgresql-foreign-key-core defines the child-to-existing-parent reference guarantee.",
      },
    ],
  }),
];

// Additional SQL and advanced-feature lessons are appended below.

const excludedEntries = [
  {
    source_anchor: "course-sources/tutorial.md:5; PostgreSQL 18 Part I overview",
    source_atom: "The tutorial assumes general computer-use knowledge and does not require prior Unix or programming experience.",
    learner_action: "Enter the course with the explicitly listed table-reading, comparison, arithmetic, and ordinary computer-use skills.",
    disposition: "assumed",
    source_role: "direct",
  },
  {
    source_anchor: "Inferred prerequisite from SQL examples throughout PostgreSQL 18 Part I",
    source_atom: "Fresh SQL cases require basic arithmetic and comparisons over supplied numbers and dates, but not prior database knowledge.",
    learner_action: "Add, average, order, and compare the small values supplied directly in a problem.",
    disposition: "assumed",
    source_role: "inferred",
  },
  {
    source_anchor: "course-sources/tutorial.md:7 and PostgreSQL 18 Part I overview, further-reading links",
    source_atom: "Part II, Part III, and Part IV provide fuller SQL, administration, and application-development coverage after the tutorial.",
    learner_action: "Use those parts as later references rather than treating their unlinked contents as mastered here.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "The requested local sources declare Part I as the course scope; the linked later parts are onward-reading recommendations rather than Part I instruction.",
  },
  {
    source_anchor: "PostgreSQL 18 §1.1 Installation, build/install reference to Chapter 17",
    source_atom: "A self-managed installation can be performed without root access, but exact installation and environment-variable setup lives in the installation chapter.",
    learner_action: "Consult environment-specific installation documentation when PostgreSQL is not already available.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "The tutorial explicitly delegates installation steps to Chapter 17, outside Part I; the course teaches diagnostic boundaries and connection settings without claiming to install software through text alone.",
  },
  {
    source_anchor: "PostgreSQL 18 §1.4 Accessing a Database, access alternatives",
    source_atom: "Graphical clients, ODBC/JDBC office tools, and custom language bindings can access PostgreSQL.",
    learner_action: "Recognize these as alternative clients without being assessed on tool-specific operation.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "The tutorial itself says those interfaces are not covered and directs application development to Part IV; the course uses psql-neutral supplied artifacts.",
  },
  {
    source_anchor: "PostgreSQL 18 §1.4 Accessing a Database, psql prompt variants",
    source_atom: "A `mydb=#` prompt indicates a database superuser, while `mydb=>` is the ordinary prompt form.",
    learner_action: "Consult access-control documentation before using superuser privileges.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "The source says superuser access controls are not important for this tutorial; assessing privileged operation would require security and authorization coverage outside the declared scope.",
  },
  {
    source_anchor: "PostgreSQL 18 §1.4 Accessing a Database, version/date/arithmetic smoke tests",
    source_atom: "`SELECT version()`, `SELECT current_date`, and `SELECT 2 + 2` are quick psql smoke tests.",
    learner_action: "Use any supplied simple SELECT as a connection check without memorizing environment-specific output.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "The environment-specific version string and sample date are demonstrations, not independent mastery targets; the course assesses command-surface and SELECT behavior with fresh cases.",
  },
  {
    source_anchor: "PostgreSQL 18 §2.1 Introduction, source-distribution build steps",
    source_atom: "Running make in `src/tutorial` prepares optional scripts and compiles tutorial C functions and types.",
    learner_action: "Use prepared tutorial scripts only when a suitable source build environment is already available.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "Building PostgreSQL source and C extensions requires a toolchain modality not supplied by the two Markdown indexes; psql `-s` and `\\i` usage is taught independently.",
  },
  {
    source_anchor: "PostgreSQL 18 §2.1 Introduction, scope note",
    source_atom: "The chapter is introductory rather than complete, and PostgreSQL includes extensions beyond standard SQL.",
    learner_action: "Treat the taught syntax as PostgreSQL 18 tutorial behavior rather than a complete portable-SQL specification.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "This is a scope boundary rather than an assessable SQL operation; PostgreSQL-specific point types and inheritance are labeled where taught.",
  },
  {
    source_anchor: "PostgreSQL 18 §2.7 Aggregate Functions, LIKE note",
    source_atom: "`LIKE 'S%'` performs pattern matching for names beginning with S in the shown example.",
    learner_action: "Treat the supplied pattern meaning as incidental when tracing that example.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "The tutorial sends full LIKE semantics to §9.7 outside Part I; no course problem requires unsupplied pattern-matching knowledge.",
  },
  {
    source_anchor: "PostgreSQL 18 §3.1 Introduction, advanced.sql note",
    source_atom: "The optional `advanced.sql` file contains examples and sample data not repeated in the documentation page.",
    learner_action: "Load that optional file only in a matching PostgreSQL source tutorial environment.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "The file contents are not present in the requested sources; every course problem instead supplies all required schema and rows.",
  },
  {
    source_anchor: "PostgreSQL 18 §3.3 Foreign Keys, final paragraph",
    source_atom: "Foreign-key behavior can be finely tuned beyond the simple parent-reference example.",
    learner_action: "Consult the full data-definition chapter before choosing advanced referential actions.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "The tutorial explicitly defers tuning details to Chapter 5, outside the requested Part I scope.",
  },
  {
    source_anchor: "PostgreSQL 18 §3.5 Window Functions, frame footnote",
    source_atom: "Window frames can be defined in additional explicit ways beyond the tutorial defaults.",
    learner_action: "Use only the default frames taught here unless a later reference supplies an explicit frame specification.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "The tutorial sends custom frame syntax to §4.2.8; teaching it from the index alone would exceed the declared scope.",
  },
  {
    source_anchor: "PostgreSQL 18 §3.6 Inheritance, detailed-reference link",
    source_atom: "Full inheritance semantics and constraint interactions are documented in §5.11.",
    learner_action: "Escalate exact production-design questions beyond the taught structural, scope, and limitation boundaries.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "The course teaches the tutorial's explicit warning but does not invent detailed behavior from a link to out-of-scope documentation.",
  },
  {
    source_anchor: "PostgreSQL 18 §3.7 Conclusion",
    source_atom: "PostgreSQL has many features beyond the introduction, and learners can seek fuller documentation or additional introductory resources.",
    learner_action: "Continue to the relevant PostgreSQL documentation after completing this bounded course.",
    disposition: "excluded-with-reason",
    source_role: "direct",
    reason: "The conclusion is an onward-learning recommendation, not a new independently assessable PostgreSQL operation.",
  },
];

const prerequisiteSpecs = [
  {
    from: "postgresql-client-server-session",
    to: "postgresql-storage-hierarchy",
    label: "Locating a database cluster requires first distinguishing the PostgreSQL server instance that manages it from a client program.",
    target_task: "Place a table and database inside the cluster managed by a named remote server.",
    required_step: "Identify which named machine/process is the server instance that owns the cluster.",
    why_not_supplied: "Supplying the owner would answer the architecture decision that the storage task is meant to diagnose.",
  },
  {
    from: "postgresql-client-server-session",
    to: "postgresql-connection-diagnosis",
    label: "Connection diagnostics require knowing whether evidence arose in the client shell, at the network endpoint, or inside the PostgreSQL server.",
    target_task: "Classify a command-not-found, unreachable-server, or rejected-role message.",
    required_step: "Locate the failure on the client/server request path before choosing a remedy.",
    why_not_supplied: "The location is the central diagnostic inference, not incidental context.",
  },
  {
    from: "postgresql-connection-diagnosis",
    to: "postgresql-database-creation",
    label: "A database-creation result can be interpreted safely only after executable, endpoint, role, and privilege failures are distinguishable.",
    target_task: "Judge whether a silent createdb return succeeded or whether a supplied error blocks creation.",
    required_step: "Interpret the earliest access diagnostic before reasoning about the requested database object.",
    why_not_supplied: "Providing the diagnosis would bypass the operational decision this prerequisite localizes.",
  },
  {
    from: "postgresql-database-creation",
    to: "postgresql-command-surfaces",
    label: "Launching psql against a named or default database requires recognizing the database target created at the shell surface.",
    target_task: "Place a psql launch, meta-command, and SQL statement at their correct surfaces.",
    required_step: "Identify the database name consumed by the psql launch command.",
    why_not_supplied: "The target task tests the cross-surface handoff from shell database selection into psql.",
  },
  {
    from: "postgresql-database-creation",
    to: "postgresql-database-removal",
    label: "Safely removing a database requires recognizing the database object and explicit target name established during creation.",
    target_task: "Audit an irreversible dropdb request for the intended whole-database target.",
    required_step: "Distinguish one named database from a table, a row set, or the omitted-name creation default.",
    why_not_supplied: "The object-boundary and name-resolution checks are the removal decision being assessed.",
  },
  {
    from: "postgresql-relational-table-shape",
    to: "postgresql-table-definition",
    label: "Defining typed columns requires knowing how a fixed column structure shapes every table row.",
    target_task: "Create a table from a supplied record design.",
    required_step: "Map each record field to one named typed column in positional structure.",
    why_not_supplied: "The mapping is the schema-design capability, so it cannot be replaced by a prewritten definition.",
  },
  {
    from: "postgresql-table-definition",
    to: "postgresql-row-insertion",
    label: "An INSERT value list can be aligned only against the target table's declared column names and types.",
    target_task: "Insert a row with an explicit reordered column list.",
    required_step: "Use the schema to pair each named column with a compatible value.",
    why_not_supplied: "Supplying the complete mapping would solve the insertion target.",
  },
  {
    from: "postgresql-row-insertion",
    to: "postgresql-bulk-copy",
    label: "Auditing COPY field order and nulls requires the row-to-column alignment already learned for INSERT.",
    target_task: "Repair a delimited file row before loading it into a declared table.",
    required_step: "Align each delimited value with the target columns and preserve unknown versus zero.",
    why_not_supplied: "Field alignment is the common data-loading capability being transferred.",
  },
  {
    from: "postgresql-client-server-session",
    to: "postgresql-bulk-copy",
    label: "Server-side COPY path checks require distinguishing files visible to the backend from files visible only to the client.",
    target_task: "Diagnose a COPY path that exists only on the client host.",
    required_step: "Locate the file-reading process on the server host.",
    why_not_supplied: "The host-boundary inference is the assessed failure mode.",
  },
  {
    from: "postgresql-table-definition",
    to: "postgresql-table-removal",
    label: "Choosing DROP TABLE requires recognizing the table object created by CREATE TABLE and distinguishing it from rows or a database.",
    target_task: "Remove one obsolete table without deleting its database or merely selected rows.",
    required_step: "Identify the requested object as the table definition plus its contained rows.",
    why_not_supplied: "Naming the object boundary is the safety decision being assessed.",
  },
  {
    from: "postgresql-relational-table-shape",
    to: "postgresql-select-list",
    label: "Constructing result columns requires distinguishing stored columns, row values, and the result shape.",
    target_task: "Return selected stored fields plus a calculated output.",
    required_step: "Map each source column or row expression to one output column.",
    why_not_supplied: "The source-to-result mapping is the SELECT-list target.",
  },
  {
    from: "postgresql-select-list",
    to: "postgresql-where-filter",
    label: "A WHERE task presupposes a source query and result columns to which row selection is applied.",
    target_task: "Return names only for rows satisfying two truth conditions.",
    required_step: "Read the candidate rows and requested output before evaluating their qualification.",
    why_not_supplied: "A complete prebuilt query would conceal whether the learner can integrate filtering with retrieval.",
  },
  {
    from: "postgresql-select-list",
    to: "postgresql-ordering",
    label: "ORDER BY operates on query result rows whose fields and source must already be identifiable.",
    target_task: "Return three fields under a deterministic two-key order.",
    required_step: "Construct the result rows and identify the available sort-key columns.",
    why_not_supplied: "The task must diagnose whether requested output and ordering are coordinated.",
  },
  {
    from: "postgresql-ordering",
    to: "postgresql-distinct",
    label: "Rejecting the false belief that DISTINCT sorts requires an independent model of how ORDER BY guarantees order.",
    target_task: "Return unique categories exactly once in guaranteed alphabetical order.",
    required_step: "Add an explicit ordering operation after duplicate removal.",
    why_not_supplied: "The separation of membership and order is the target misconception.",
  },
  {
    from: "postgresql-select-list",
    to: "postgresql-inner-join",
    label: "A join task must construct result columns from matched row pairs rather than from one table's row alone.",
    target_task: "Return an order identifier and customer name from matching rows.",
    required_step: "Build the requested two-source result shape after applying the pairing condition.",
    why_not_supplied: "Providing the output mapping would hide whether the matched pair is understood.",
  },
  {
    from: "postgresql-inner-join",
    to: "postgresql-join-qualification",
    label: "Column qualification matters only after the learner can identify the two table instances participating in each matched pair.",
    target_task: "Repair a join whose two source tables both contain name and code columns.",
    required_step: "Assign each requested value to one side of the matched pair before prefixing it.",
    why_not_supplied: "The source-side distinction is the ambiguity the task must diagnose.",
  },
  {
    from: "postgresql-inner-join",
    to: "postgresql-outer-join",
    label: "Outer-join preservation extends the inner matching rule with explicit treatment of otherwise unmatched rows.",
    target_task: "Compute matched pairs plus a preserved unmatched left row with null right fields.",
    required_step: "First determine which pairs satisfy the ordinary join condition and which rows remain unmatched.",
    why_not_supplied: "Supplying match status would solve the core comparison inherited from inner joins.",
  },
  {
    from: "postgresql-join-qualification",
    to: "postgresql-self-join",
    label: "A self join can compare two rows from one table only by assigning and qualifying two distinct table roles.",
    target_task: "Compare containing and contained intervals from one table.",
    required_step: "Keep each same-named column bound to the correct alias role.",
    why_not_supplied: "Alias-role discipline is the essence of the self-join task.",
  },
  {
    from: "postgresql-select-list",
    to: "postgresql-aggregate-reduction",
    label: "An aggregate is a result-column expression whose input field and output shape must be identified.",
    target_task: "Return one maximum value from a supplied column.",
    required_step: "Choose the input column and place the aggregate in the result list.",
    why_not_supplied: "Those choices define the aggregate result being assessed.",
  },
  {
    from: "postgresql-aggregate-reduction",
    to: "postgresql-grouped-aggregates",
    label: "Per-group results require first knowing how the chosen aggregate reduces one input set.",
    target_task: "Calculate count and maximum separately for each team.",
    required_step: "Apply the same reduction independently inside each key partition.",
    why_not_supplied: "Precomputing group reductions would remove the transferable aggregate operation.",
  },
  {
    from: "postgresql-grouped-aggregates",
    to: "postgresql-aggregate-filter-stages",
    label: "HAVING can be evaluated only after the learner can form group result rows and their aggregate values.",
    target_task: "Keep groups whose completed maximum passes a threshold.",
    required_step: "Compute each group's aggregate before evaluating the HAVING condition.",
    why_not_supplied: "The before/after-stage distinction would be bypassed by supplied group results.",
  },
  {
    from: "postgresql-where-filter",
    to: "postgresql-aggregate-filter-stages",
    label: "Contrasting WHERE with HAVING requires an established model of per-source-row Boolean filtering.",
    target_task: "Count only valid rows, then filter completed groups by count.",
    required_step: "Evaluate WHERE on each input row before forming groups.",
    why_not_supplied: "Preselecting the inputs would hide the stage error the lesson diagnoses.",
  },
  {
    from: "postgresql-aggregate-reduction",
    to: "postgresql-aggregate-subquery",
    label: "The inner query must independently reduce rows to the scalar extreme used by the outer comparison.",
    target_task: "Return every row tied for the maximum value.",
    required_step: "Calculate the nested maximum before testing outer rows against it.",
    why_not_supplied: "Giving the extreme value would remove the nested aggregate step.",
  },
  {
    from: "postgresql-where-filter",
    to: "postgresql-aggregate-subquery",
    label: "The outer query locates source rows by applying a Boolean equality to the completed subquery value.",
    target_task: "Return every item whose quantity equals the nested maximum.",
    required_step: "Evaluate the outer equality for each candidate row, including ties.",
    why_not_supplied: "The row-selection step is necessary to distinguish value aggregation from row identity.",
  },
  {
    from: "postgresql-grouped-aggregates",
    to: "postgresql-aggregate-filter-option",
    label: "A per-aggregate FILTER task compares multiple reductions inside the same group.",
    target_task: "Compute a filtered count beside an all-row maximum per team.",
    required_step: "Form each team's common row set before deriving aggregate-specific subsets.",
    why_not_supplied: "The shared group is needed to diagnose scope differences between neighboring aggregates.",
  },
  {
    from: "postgresql-where-filter",
    to: "postgresql-aggregate-filter-option",
    label: "FILTER reuses a row-level Boolean condition but changes its scope from the whole query to one aggregate call.",
    target_task: "Count only open rows without hiding closed rows from max.",
    required_step: "Evaluate the supplied truth condition on each aggregate input row.",
    why_not_supplied: "The scope transfer from WHERE semantics is the misconception being tested.",
  },
  {
    from: "postgresql-where-filter",
    to: "postgresql-update",
    label: "A targeted UPDATE changes exactly the rows for which its WHERE condition is true.",
    target_task: "Adjust values only for active rows after a boundary date.",
    required_step: "Evaluate the compound condition row by row before applying SET expressions.",
    why_not_supplied: "Selecting the target rows is the safety-critical part of the update task.",
  },
  {
    from: "postgresql-where-filter",
    to: "postgresql-delete",
    label: "A safe DELETE depends on exact row-selection semantics and the meaning of an omitted qualification.",
    target_task: "Remove expired rows while preserving every boundary-date row.",
    required_step: "Evaluate the strict comparison for each row and identify survivors.",
    why_not_supplied: "Prelisting affected rows would conceal the destructive filter decision.",
  },
  {
    from: "postgresql-join-qualification",
    to: "postgresql-view",
    label: "A view over a multi-table query must expose unambiguous, deliberately selected interface columns.",
    target_task: "Define a reusable enrollment-name view over three tables.",
    required_step: "Construct the qualified underlying joins and output schema before naming the query.",
    why_not_supplied: "The interface is only trustworthy if the learner can verify its underlying field sources.",
  },
  {
    from: "postgresql-row-insertion",
    to: "postgresql-foreign-key",
    label: "Foreign-key enforcement is observed when a proposed child INSERT maps a reference value into the constrained column.",
    target_task: "Predict acceptance or rejection of a child row under a supplied parent key set.",
    required_step: "Align the child reference field and compare its value with existing parent keys.",
    why_not_supplied: "The constraint evidence comes from applying insertion semantics to the reference.",
  },
  {
    from: "postgresql-transaction-atomicity",
    to: "postgresql-transaction-blocks",
    label: "Choosing COMMIT or ROLLBACK requires understanding the complete versus canceled outcomes of one atomic unit.",
    target_task: "Wrap two coordinated updates and select the correct terminal command after validation.",
    required_step: "Classify whether the whole multi-step operation may take effect.",
    why_not_supplied: "The outcome decision is the purpose of explicit block control.",
  },
  {
    from: "postgresql-update",
    to: "postgresql-transaction-blocks",
    label: "Tracing a transaction block's final state requires calculating the UPDATE effects inside the block.",
    target_task: "Compute two ordered balance updates and then apply COMMIT or ROLLBACK.",
    required_step: "Derive each intermediate row value before the block outcome is chosen.",
    why_not_supplied: "Supplying intermediate values would remove genuine SQL work from the transaction task.",
  },
  {
    from: "postgresql-transaction-blocks",
    to: "postgresql-savepoints",
    label: "A savepoint has meaning only inside an open transaction whose eventual COMMIT or ROLLBACK outcome remains under control.",
    target_task: "Keep pre-marker changes, discard a mistaken branch, and commit corrected work.",
    required_step: "Track which statements remain inside the same open transaction before its terminal command.",
    why_not_supplied: "The learner must distinguish partial rollback from ending the whole block.",
  },
  {
    from: "postgresql-aggregate-reduction",
    to: "postgresql-window-partitions",
    label: "A partitioned window average reuses aggregate calculation while changing the result from collapsed groups to per-row values.",
    target_task: "Attach a department average to every employee row.",
    required_step: "Calculate the aggregate over each partition before attaching it to member rows.",
    why_not_supplied: "The transfer from reduction to per-row window output is the target distinction.",
  },
  {
    from: "postgresql-window-partitions",
    to: "postgresql-window-order",
    label: "row_number restarts and orders independently inside each previously defined partition.",
    target_task: "Assign descending score positions within every team.",
    required_step: "Separate rows into their team partitions before numbering.",
    why_not_supplied: "Supplying partitions would conceal the reset behavior being assessed.",
  },
  {
    from: "postgresql-ordering",
    to: "postgresql-window-order",
    label: "Deterministic window numbering requires applying ordered keys and explicit tie breakers.",
    target_task: "Number equal-salary employees deterministically by employee ID.",
    required_step: "Apply primary and tie-break keys in left-to-right order.",
    why_not_supplied: "Tie resolution is the main window-order error model.",
  },
  {
    from: "postgresql-window-order",
    to: "postgresql-window-frame",
    label: "The default frame endpoint and peer groups are defined by the values in the window ORDER BY.",
    target_task: "Compute a running sum with tied ordered values.",
    required_step: "Identify order peers before choosing the frame endpoint.",
    why_not_supplied: "Peer detection is the boundary behavior the frame task diagnoses.",
  },
  {
    from: "postgresql-window-order",
    to: "postgresql-window-phase",
    label: "Filtering top-N rows requires first producing a deterministic row_number value inside the subquery.",
    target_task: "Return the two highest-salary rows per department through an outer filter.",
    required_step: "Calculate ordered per-partition positions before the outer WHERE can use them.",
    why_not_supplied: "A prewritten position column would remove the window calculation from the task.",
  },
  {
    from: "postgresql-aggregate-filter-stages",
    to: "postgresql-window-phase",
    label: "Window input is the virtual table remaining after same-level WHERE, GROUP BY, and HAVING stages.",
    target_task: "Predict which grouped rows participate in a later window ranking.",
    required_step: "Apply the earlier source/group filters before the window stage.",
    why_not_supplied: "Stage ordering is the core placement concept.",
  },
  {
    from: "postgresql-window-frame",
    to: "postgresql-named-window",
    label: "Reusing a named window also reuses its partition, ordering, and default-frame implications.",
    target_task: "Make two window aggregates share one named behavior.",
    required_step: "Verify that both calls truly require the same complete specification.",
    why_not_supplied: "Deciding whether behavior is identical is the reuse-safety target.",
  },
  {
    from: "postgresql-table-definition",
    to: "postgresql-inheritance",
    label: "Deriving an inherited child row requires reading parent and child CREATE TABLE column definitions.",
    target_task: "Construct a child table that adds one field to two parent fields.",
    required_step: "Identify which typed columns the parent already supplies.",
    why_not_supplied: "The parent-plus-child schema derivation is the inheritance target.",
  },
  {
    from: "postgresql-inheritance",
    to: "postgresql-inheritance-scope",
    label: "Default parent scope can include descendants only after the parent/child hierarchy and inherited rows are understood.",
    target_task: "Compare results from FROM parent and FROM ONLY parent.",
    required_step: "Identify which rows are stored directly versus in descendant tables.",
    why_not_supplied: "Row location within the hierarchy determines the requested result.",
  },
  {
    from: "postgresql-select-list",
    to: "postgresql-inheritance-scope",
    label: "The ONLY distinction is exercised through SELECT output and, by transfer, UPDATE or DELETE table references.",
    target_task: "Return IDs from only the direct parent table.",
    required_step: "Construct the SELECT source and requested result fields around the ONLY table reference.",
    why_not_supplied: "The task must remain executable SQL rather than isolated keyword recall.",
  },
  {
    from: "postgresql-inheritance",
    to: "postgresql-inheritance-limitations",
    label: "The constraint warning is a boundary on claims made about an existing inheritance hierarchy.",
    target_task: "Review a proposal that infers global uniqueness from INHERITS.",
    required_step: "Separate the supported structural inheritance claim from the unsupported enforcement claim.",
    why_not_supplied: "The distinction is the design-review capability.",
  },
  {
    from: "postgresql-foreign-key",
    to: "postgresql-inheritance-limitations",
    label: "Rejecting automatic integration requires knowing the ordinary parent-key existence guarantee a foreign key would otherwise provide.",
    target_task: "Evaluate whether a parent-targeted foreign key automatically accepts descendant rows.",
    required_step: "State the normal reference guarantee before applying the inheritance limitation.",
    why_not_supplied: "Without the base constraint model, the warning becomes ungrounded slogan recall.",
  },
];

const edges = [
  ...prerequisiteSpecs.map(({ from, to, label }) => ({
    from,
    to,
    kind: "prerequisite",
    weight: 1,
    metadata: { label },
  })),
  {
    from: "postgresql-transaction-atomicity",
    to: "postgresql-transaction-durability",
    kind: "association",
    weight: 0.5,
    metadata: { label: "Both are transaction guarantees, but complete effect and crash survival answer independent questions." },
  },
  {
    from: "postgresql-transaction-atomicity",
    to: "postgresql-transaction-visibility",
    kind: "association",
    weight: 0.5,
    metadata: { label: "Atomic final effect and concurrent visibility are related guarantees without being learning gates for one another." },
  },
  {
    from: "postgresql-outer-join",
    to: "postgresql-inner-join",
    kind: "encompassing",
    weight: 0.7,
    metadata: { label: "Every outer-join problem first identifies the ordinary matching pairs before deciding which unmatched rows to preserve." },
  },
  {
    from: "postgresql-self-join",
    to: "postgresql-join-qualification",
    kind: "encompassing",
    weight: 0.8,
    metadata: { label: "Every self-join task qualifies same-named columns through two explicit aliases." },
  },
  {
    from: "postgresql-grouped-aggregates",
    to: "postgresql-aggregate-reduction",
    kind: "encompassing",
    weight: 0.8,
    metadata: { label: "Each grouped-aggregate problem repeatedly calculates count, sum, average, minimum, or maximum inside group inputs." },
  },
  {
    from: "postgresql-aggregate-filter-stages",
    to: "postgresql-grouped-aggregates",
    kind: "encompassing",
    weight: 0.7,
    metadata: { label: "The filter-stage bank computes group aggregates before testing HAVING conditions." },
  },
  {
    from: "postgresql-view",
    to: "postgresql-join-qualification",
    kind: "encompassing",
    weight: 0.6,
    metadata: { label: "The authored view construction tasks expose qualified fields from underlying joins as a stable interface." },
  },
  {
    from: "postgresql-transaction-blocks",
    to: "postgresql-update",
    kind: "encompassing",
    weight: 0.6,
    metadata: { label: "Transaction-block traces calculate the effects of concrete UPDATE statements before applying the block outcome." },
  },
  {
    from: "postgresql-savepoints",
    to: "postgresql-transaction-blocks",
    kind: "encompassing",
    weight: 0.8,
    metadata: { label: "Every savepoint problem tracks one open BEGIN block through partial rollback and a final COMMIT decision." },
  },
  {
    from: "postgresql-window-partitions",
    to: "postgresql-aggregate-reduction",
    kind: "encompassing",
    weight: 0.7,
    metadata: { label: "Partitioned window tasks calculate an aggregate over each related-row set before attaching it to individual rows." },
  },
  {
    from: "postgresql-inheritance-scope",
    to: "postgresql-inheritance",
    kind: "encompassing",
    weight: 0.7,
    metadata: { label: "Every ONLY-scope task distinguishes direct parent rows from rows stored in inherited descendants." },
  },
];

const course = {
  id: courseID,
  title: "PostgreSQL Tutorial: From Tables to Trustworthy Data Work",
  description: "Build, query, combine, summarize, change, and protect a small PostgreSQL database while learning the boundaries that keep results and data trustworthy.",
  source: "course-sources/tutorial.md and course-sources/tutorial-sql.md, with linked PostgreSQL 18 Part I tutorial sections resolved on 2026-07-13; see companion source map",
  media_assets: [],
  nodes: lessons.map((item) => item.graph),
  edges,
  inter_course_edges: [],
};

const sourceMap = {
  course_id: courseID,
  scope: [
    "course-sources/tutorial.md:1-33",
    "course-sources/tutorial-sql.md:1-15",
    "Linked PostgreSQL 18 Part I Tutorial sections 1.1-1.4, 2.1-2.9, and 3.1-3.7 as resolved from the two indexes on 2026-07-13",
  ],
  source_resolution: {
    local_indexes: ["course-sources/tutorial.md", "course-sources/tutorial-sql.md"],
    linked_documentation_version: "PostgreSQL 18 documentation (site identified itself as 18.4 on 2026-07-13)",
    stable_base: "https://www.postgresql.org/docs/18/",
  },
  course_promise: "Learn to turn stored records into precise answers and safe changes in PostgreSQL, culminating in multi-table, grouped, transactional, and per-row analytical work.",
  opening_disclosure: "The first lesson shows the record-to-answer destination in plain language and explicitly defers SQL spelling, setup, and advanced terms.",
  target_learner: "A learner comfortable using a computer who has not previously used Unix, programming, SQL, or a relational database.",
  available_modalities: ["learner-facing Markdown", "SQL and shell code blocks", "small data tables", "accessible static SVG diagrams"],
  tools_required: ["No tool is required to solve the supplied problems; an optional PostgreSQL 18 psql session can be used for hands-on transfer."],
  assumed_knowledge: [
    "read short prose and small tables",
    "compare whole numbers, decimals, dates, and simple text labels",
    "perform basic arithmetic including sums and averages when all needed values are supplied",
    "recognize a computer file path and a running application at an ordinary-user level",
  ],
  entries: [...lessons.flatMap((item) => item.sources), ...excludedEntries],
  representation_ledger: lessons.map((item) => item.representation),
  terminology_ledger: lessons.flatMap((item) => item.terms),
  dependency_witnesses: prerequisiteSpecs,
};

fs.writeFileSync(graphFile, `${JSON.stringify(course, null, 2)}\n`);
fs.writeFileSync(sourceMapFile, `${JSON.stringify(sourceMap, null, 2)}\n`);
console.log(JSON.stringify({ graphFile, sourceMapFile, nodes: course.nodes.length, edges: course.edges.length }, null, 2));
