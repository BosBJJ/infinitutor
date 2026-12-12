# Infinitutor

An adaptive web app for learning math and preparing for university math
placement assessments. It's inspired by knowledge-space learning:
an adaptive assessment maps what you know, and learning mode then teaches only
the topics you're ready for.

Go backend (standard library only, no dependencies) with a vanilla JS frontend
embedded in the binary.

![Infinitutor Dashboard](screenshots/dashboard.png)

## Screenshots

### Adaptive Assessment
Identify existing knowledge and learning gaps through
an adaptive mathematics assessment.

![Assessment](screenshots/assessment.png)

### Prerequisite-Based Learning
Topics unlock as students master prerequisite concepts,
creating a personalized learning path.

![Topic Mastery](screenshots/topic-mastery.png)

### Interactive Lessons
Learn mathematical concepts through vocabulary definitions,
conceptual explanations, and common mistake warnings.

![Lesson](screenshots/lesson.png)

### Step-by-Step Worked Examples
Reveal individual solution steps or view complete explanations
before attempting generated practice problems.

![Worked Example](screenshots/worked-example.png)

![Explanation](screenshots/explanation.png)

### Progress Tracking
Track mastery, practice accuracy, learning streaks,
activity history, and personalized learning goals.

![Progress](screenshots/progress.png)

### Course Readiness
Identify knowledge gaps and track readiness for mathematics
courses ranging from Beginning Algebra to Calculus I.

![Course Readiness](screenshots/course-readiness.png)


## Run

```bash
go run .
```

Then open http://localhost:8080. Options:

```bash
go run . -addr 127.0.0.1:9000 -data /path/to/store.json
```

Data is saved to `data/store.json` by default (created on first use).

To build a single binary: `go build -o infinitutor .`

## Test

```bash
go test ./...
```

The tests generate 400 problems for every topic and check that each problem's
own answer is graded correct. They also cover the answer checker (factored,
expanded and simplified forms, fractions, inequalities), parser precedence,
assessment convergence, and mastery and review rules.

## How it works

**Topics and prerequisites.** 63 topics in 13 areas, from arithmetic through
the precalculus topics a calculus placement test covers (polynomial and
rational graphs, trig graphs and equations, the laws of sines and cosines,
sequences, conic sections), form a prerequisite graph (`internal/catalog`). Each topic has a
procedural generator, so problems never run out, and every problem comes with
a step-by-step worked solution.

**Placement assessment** (`internal/engine/assessment.go`). At most 30
questions. It starts easy, on one of a few early topics picked at
random (order of operations, fractions, exponent rules, multi-step equations,
slope, percents). After a right answer the next question is harder, and after a
miss it's easier, where "harder" means a topic that builds on more topics.
Within that direction it asks about the uncertain topic that best splits the
remaining uncertain topics. A correct answer marks that topic and
all its prerequisites as known. A miss or "I don't know" marks it and
everything that depends on it as unknown. A few answers are a word from a
short list (the name of a conic, say), which a guess could hit: a correct one
doesn't count yet, the topic gets a second, fresh question, and even two in a
row credit just that topic, not its prerequisites.

Thirty questions can't reach all 63 topics. When the questions run out, a
student who answered nearly everything right (at least 12 correct and 85%)
is assumed to know each untested topic whose prerequisites they know. Topics
below a miss stay unknown, and a weak or guessing student gets nothing this
way. A test with simulated students checks that this rarely credits a topic
the student doesn't know. Anything else never pinned down counts as not yet
known. The result is a 0–100 score (the percent of topics mastered) plus a
suggested course. **The course cutoffs are illustrative; every university
sets its own.**

The dashboard says where each mastered topic's credit came from: answered
correctly, assumed from other answers (a harder topic that builds on it was
answered correctly, or it was filled in as above), or mastered in practice.
Review checks assumed topics.

**Search.** The search box at the top of the dashboard filters the topic list
as you type. It matches topic names, areas, glossary words and lesson text,
with aliases such as "sqrt" for square roots, so "square ro" narrows to the
square-root topics. Topics whose name matches are listed first; topics that
only use the term (in their key words or lesson idea) sit under a collapsed
"Also uses …" line. If no name matches, every match is listed. It works
together with the class filter.

**Lessons.** The first time you open a topic, you get a lesson before any
questions. Lessons are written for beginners and are the same at every
mastery level. Each one has:

- words to know
- the key idea
- why the method works, with a small worked illustration
- the method as numbered steps
- a tip
- a worked example you reveal one step at a time

"See an example" brings up a fresh worked example at any point during
practice. Lesson text is in `internal/lessons`.

**Figures.** Wherever a picture carries the idea, there is one: coordinate
graphs (lines with slope triangles, parabolas with their vertex and
x-intercepts, function graphs with domains, transformations and inverses),
number lines for integers, inequalities and absolute value, right triangles
with their sides named, the unit circle and angles in standard position, and
models such as fraction bars, area boxes and function machines. They appear
under a lesson's key idea, inside worked solution steps, and in practice
questions that are about reading a graph or a shape. Figures are SVG drawn by
`internal/figures`, styled from `style.css`.

**Glossary.** Words such as GCF, coefficient, or perfect square are
underlined wherever they appear: lessons, problems, and solution steps.
Click or tap one for a plain-language definition. The definitions are in
`internal/glossary`.

**Learning path.** The dashboard shows one recommended "Up next" topic, a
preview of the next two, and the rest of the unlocked topics under a collapsed
"Choose a different topic". The path goes fundamentals-first: topics with the
shortest prerequisite chain come first, then curriculum order.

**Learning mode.** You can work on any topic whose prerequisites you've
mastered. Three correct answers in a row master it; a miss costs one step of
progress. "Explain" shows the worked solution without any penalty. Mastered topics stay
green and open: click one in "All topics" to see its lesson again and
practice it as a refresher. A miss there doesn't take the mastery away. Locked
topics stay locked until their prerequisites are mastered.

**Class filter.** Under "All topics", pick a class (Beginning Algebra,
Intermediate Algebra, College Algebra, Trigonometry, Precalculus, or
Calculus I) to see the topics to master to be ready for that class, with how many
you've mastered. A note says it's a checklist to prepare with, not
everything the class teaches. For Calculus I it shows the algebra and trig
skills calculus leans on. After an assessment, the suggested class is marked. The class lists are in
`internal/catalog/courses.go`.

**Progress page** (`internal/engine/progress.go`). A page of its own, linked
from the top bar: mastery score, topics mastered, a daily practice streak,
topics mastered this week, practice totals and accuracy; the next goals (the
next score mark, the class you're furthest along in, the next streak length)
with progress bars; a five-week practice calendar; charts of assessment scores
and topics mastered over time; readiness for each class; mastery by area; and
recently mastered topics. Practice numbers count Learn and Review answers only,
not assessment answers.

**Review mode.** Asks about your least recently practiced mastered topics. A
miss sends the topic back to your learning list, like a knowledge check.

**Answer checking** (`internal/problems/check.go`, `check_typed.go`,
`internal/mathexpr`). Every answer is typed; there is no
multiple choice. Answers are parsed as math. The checker accepts:

- fractions, mixed numbers, `sqrt()`, `pi`
- implicit multiplication (`2x`, `x(x+1)`)
- inequalities and ordered pairs
- lists of solutions in any order
- solution sets as inequalities (`x < -2 or x >= 3`, `-2 <= x < 3`,
  `x != 1`) or interval notation (`(-inf, -2) U [3, inf)`)
- equations, accepted in any equivalent form (`y = 2x + 1` or
  `2x - y + 1 = 0`; a circle in standard or expanded form)
- a word from a short list, such as `ellipse` or `infinity`

Expressions are compared by evaluating them at sample points. Form checks
catch answers that are equivalent but unfinished: not fully factored, not
multiplied out, not simplified, a square root not simplified, not a single fraction, or a fraction not in
lowest terms. Those get a "try again" message instead of being marked wrong.
A live preview shows the typed answer as formatted math.

**Reviewing a test.** Every assessment question is saved with the problem's
seed and what the student typed, so a finished test can be reopened question
by question: the prompt, their answer, the correct answer and the worked
solution, filterable to just the missed ones. Open it from "See answers" on
the dashboard, the Progress page or the end of a test. Tests taken before
this was added keep only their score.

**Light and dark mode.** The page follows the device's light/dark setting.
The ☀/☾ button in the top bar overrides it, and the choice is remembered in
that browser. All colors are CSS variables in `style.css`, with the dark
values under `:root[data-theme="dark"]`.

## Layout

`main.go` only reads flags and starts the server. Everything else is a package
under `internal/`; each one depends only on the ones listed above it.

| Package | Files | Purpose |
|---|---|---|
| `mathfmt` | `numbers.go`, `render.go` | Integer and exact-fraction arithmetic; math as HTML or typed text |
| `mathexpr` | `mathexpr.go` | Expression parser, evaluator, and HTML renderer for answers |
| `glossary` | `glossary.go`, `glossary_precalc_*.go` | Plain-language definitions behind the tap-to-define words |
| `figures` | `figures.go`, `plane.go`, `numberline.go`, `geometry.go`, `models.go`, `extra_*.go` | SVG graphs and charts, number lines, triangles, unit circle, and models |
| `problems` | `check.go`, `check_typed.go`, `gen_basic.go`, `gen_algebra.go`, `gen_advanced.go`, `gen_precalc_*.go` | Answer types and grading; a problem generator for every topic |
| `catalog` | `catalog.go`, `courses.go` | Areas, topics, prerequisite graph, and the classes each topic belongs to; makes a problem from (topic, seed) |
| `lessons` | `lessons.go`, `lessons_basic.go`, `lessons_algebra.go`, `lessons_advanced.go`, `lessons_precalc_*.go` | A beginner lesson for every topic |
| `store` | `store.go` | Profiles and progress, saved to a JSON file |
| `engine` | `assessment.go`, `practice.go`, `summary.go`, `progress.go` | Placement assessment, learning and review, dashboard and progress-page summaries |
| `web` | `web.go`, `static/` | The frontend (`index.html`, `app.js`, `style.css`), embedded in the binary |
| `server` | `server.go` | HTTP server and JSON API |

Tests sit next to the code they cover (`*_test.go` in each package).

Profiles are name-only, with no passwords. This application is intended for local personal use on a trusted computer. Do not expose it to the internet or an untrusted network.

Infinitutor is an independent study tool, not affiliated with or endorsed by ALEKS or McGraw Hill. Its assessment is not an official placement test, and the course recommendations are illustrative only.

## Development and provenance

This project was created through human-directed AI coding agents. The project owner defined the requirements, directed feature development, requested testing, identified issues, and guided fixes. The initial source implementation was generated entirely by AI.
