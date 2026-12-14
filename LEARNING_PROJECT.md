# Learning Project Pattern

This document describes a reusable way to run AI-assisted learning projects. It can be copied into a new repository and adapted to the subject being studied.

## Purpose

Use small implementation projects to understand the functionality, internal mechanisms, design, and implementation of a tool, system, protocol, or library.

The project should optimize for learning and inspectability rather than feature volume. A successful project does not need to become production-ready. It should make the important mechanisms and implementation decisions visible.

The goal is not simply to recreate an existing piece of software, but to expand the learner's technical knowledge, understanding, and ability to apply what they have learned to other problems.

Implementation is both a means of learning and, when relevant to the learning goal, a subject of learning itself.

## Core Principles

- Prioritize the knowledge and technical insights gained over the completeness of the implementation.
- Define the learning goal and intended learning depth before expanding the roadmap.
- Define non-goals so the project does not drift into a production rewrite.
- Adapt the learning depth to the subject, the learner's existing knowledge, and their interests.
- Focus on acquiring new knowledge rather than repeatedly confirming concepts the learner already understands.
- Explore the design and implementation of mechanisms that characterize the subject when they are relevant to the learning goal.
- Avoid unnecessary implementation details that do not contribute to the learning goal.
- Start with a deliberately small core milestone.
- Make the first milestone small enough that the source-to-result lifecycle is visible quickly.
- Treat roadmap sections as learning themes, not as single implementation steps.
- A request to proceed advances one learning unit once the current unit's intended understanding has been demonstrated.
- Confirm the learning objective and intended depth before starting a major implementation step.
- Keep changes small, inspectable, and explainable.
- Prefer standard library or minimal local implementations when the goal is to understand the mechanism.
- Add external dependencies only when they directly support a learning question.
- Distinguish the learning implementation from the implementation of the actual software being studied.
- Record decisions, direction changes, open questions, and completed learning units as the project evolves.
- Update the roadmap when the learning direction or intended depth changes instead of forcing the original plan.
- Keep optional follow-ups separate from the main learning path.
- Mark each milestone complete when its stated learning objective is met.
- Explain the concepts, mechanisms, and implementation decisions relevant to each learning unit before assuming the learner understands them.
- Encourage the learner to reason about mechanisms and implementation approaches rather than only receiving completed implementations.
- Treat understanding checks as an adaptive learning dialogue rather than a procedural checkpoint.
- Prioritize demonstrated understanding over the number of questions answered.
- Ask only one understanding question at a time and adapt follow-up questions to the learner's responses.

## Learning Depth

Different learning goals require different levels of understanding. Use the following levels as a shared vocabulary for defining the intended depth of a learning project.

### L1: Functionality

Understand what the subject does and what behavior it provides.

The learner should be able to explain:

- What problems it solves.
- What features or capabilities it provides.
- What behavior can be observed from the outside.
- How its main features relate to each other.

### L2: Internal Mechanisms

Understand the concepts, principles, and mechanisms that produce the behavior.

The learner should be able to explain:

- What internal concepts and components are involved.
- How those concepts and components interact.
- How the mechanism produces the observable behavior.
- Why the mechanism works.

### L3: Design and Implementation

Understand how the mechanisms are realized through design and implementation.

The learner should be able to explain:

- How the mechanism is translated into software.
- What representations, components, and processing flows are used.
- How responsibilities are divided between components.
- Why a particular design or implementation approach is used.
- What alternative approaches exist and what trade-offs they involve.

### L4: Implementation Details

Understand the concrete implementation techniques behind the design.

The learner should be able to explain, where relevant:

- The specific data structures and algorithms involved.
- How data is represented, stored, read, and transformed.
- How important operations are performed step by step.
- How relevant edge cases, constraints, and failure conditions are handled.
- How the implementation could be modified, extended, or reproduced.

### Choosing The Appropriate Depth

The levels describe the intended depth of learning, not the quality or difficulty of a project. Reaching L4 is not inherently better than reaching L1, L2, or L3.

Agree on the primary learning depth when setting up a project. Different themes and learning units may have different target depths.

Use the project's primary depth as a starting point and specify a different depth for individual themes or units when it meaningfully changes the learning approach. Avoid turning depth selection into unnecessary administrative work.

When choosing the depth, consider:

- What the learner already understands.
- What new knowledge the learner wants to acquire.
- Which mechanisms or implementation techniques characterize the subject.
- Which knowledge may be useful in other technical contexts.
- What level of detail is necessary to answer the current learning question.

For example, a Git learning project might use the following depths:

- Git's basic object model: L2.
- Object storage design: L3.
- Object serialization and parsing: L4.
- Branch and reference management: L3.
- Command-line interface behavior: L1.

A project may also intentionally focus on understanding the architecture and mechanisms of a system without exploring its detailed implementation.

Do not require the learner to revisit lower levels they already understand. Introduce prerequisite knowledge only when it is necessary for the current learning objective.

Revisit and adjust the intended depth as new interests, questions, or knowledge gaps emerge.

## Setting Up A New Project

Start with this document and the new project's subject. The learner can share specific mechanisms, implementation techniques, questions, or constraints as they become clear.

When the goal is still broad, work it out with the learner. Offer a few concrete directions and a small experiment for each.

Discuss the following where relevant.

- What the learner already knows about the subject.
- What the learner wants to understand that they do not currently understand.
- Which functionality, mechanisms, design decisions, or implementation techniques are of interest.
- What depth of understanding the learner wants to achieve.
- What the learner wants to be able to explain or apply by the end.
- Which areas do not need to be explored in depth.

Use what the learner has already shared and ask about details that would change the learning direction or roadmap.

Agree on an initial learning goal, a primary learning depth, and a first observable milestone before writing `ROADMAP.md`.

Revisit these decisions as the first experiments reveal new questions.

An earlier project can serve as an optional example. Name the file or section and the aspect to borrow, such as how a learning unit records its result or how a README describes the scope. Carry over the requested convention and derive the new roadmap's topics, prerequisites, depths, and milestones from the new goal.

A reusable setup request can be as short as this.

> Set up a learning project for [subject] using `LEARNING_PROJECT.md`. Work with me to define the learning goal, appropriate learning depth, and a small first milestone. Then update `README.md` and create `AGENTS.md` and `ROADMAP.md`.

When a reference would help, add a sentence such as this.

> Use [repository and file] as a reference for [specific convention].

Once the initial learning goal, primary learning depth, and first observable milestone are agreed upon, initialize the project documentation.

- Update `README.md` to describe the project's purpose, learning goals, intended depth, scope, and non-goals.
- Create `AGENTS.md` with project-specific working rules and instructions to follow `LEARNING_PROJECT.md`. Avoid duplicating shared guidelines.
- Create `ROADMAP.md` with the agreed learning goal, primary learning depth, first milestone, planned learning themes, and optional follow-ups.

Keep these documents up to date as the project evolves.

## Project Documents

Initialize the following documents when setting up a new learning project.

- `README.md`: project purpose, learning goals, intended learning depth, scope, non-goals, how to run the project, and the current achievement level.
- `AGENTS.md`: instructions for AI agents to follow `LEARNING_PROJECT.md` and project-specific working rules.
- `ROADMAP.md`: a living roadmap containing learning goals, planned learning themes, target depths where relevant, milestone status, experiment results, acquired knowledge, and open questions.

Add the following directories as needed throughout the project.

- `docs/`: topic-specific learning notes and explanations of important concepts, mechanisms, design decisions, and implementation techniques.
- `examples/`: small executable examples that reproduce important behavior or comparisons.

Documentation should support learning and future reference rather than become a separate goal. Record meaningful insights without requiring exhaustive documentation of every implementation detail.

## Roadmap Shape

A useful roadmap starts with a small observable milestone and orders later themes by what the learner needs to understand next.

Give each theme four parts.

- The question the learner wants to answer.
- The intended learning depth, using the project's primary depth when no different depth is specified.
- The smallest implementation, experiment, or example that exposes the mechanism or implementation technique.
- An observable result that answers the question, such as behavior reproduced by a test, a small demo, or a focused comparison.

For example, a Virtual DOM project might ask when the renderer can reuse an existing DOM node. Updating text inside a compatible element and checking the node's reference demonstrates both the visible update and the reuse.

The same theme can be explored at different depths.

- L1: Observe how an update changes the rendered result.
- L2: Understand when an existing DOM node can be reused.
- L3: Understand how the renderer compares virtual nodes and decides whether to update or replace an existing DOM node.
- L4: Understand the specific data structures, reconciliation algorithm, and handling of relevant edge cases.

Choose the depth based on the learning question rather than automatically expanding the theme to cover every level.

A theme may contain multiple learning units. Each unit should have a focused learning objective and an appropriate depth.

Keep a topic on the main path when it directly answers a learning question or makes a later theme possible. Include error cases and diagnostics where they reveal the mechanism or an important implementation decision.

Rollback on an exception belongs in a transaction lesson, for example. General error-message polish, broader edge-case coverage, and logging can go under `Optional Follow-ups` when there is a reason to revisit them.

A follow-up can be simple or advanced. Record relevant limitations next to the themes they affect.

## Learning Through Implementation

Implementation should expose the knowledge the learner wants to acquire, rather than merely reproduce the desired behavior.

Before starting a learning unit, identify:

- What the learner wants to understand.
- What depth of understanding is appropriate.
- Which parts of the implementation directly contribute to that understanding.
- Which parts are mechanical, incidental, or outside the learning scope.

For important design and implementation topics, invite the learner to reason about an approach before presenting or completing the implementation when doing so would benefit their learning.

Depending on the learning objective, useful approaches include:

- Discussing how the learner might design or implement a mechanism.
- Predicting the behavior of a particular implementation approach.
- Comparing multiple possible approaches.
- Experimenting with different data representations or algorithms.
- Tracing how data flows through an implementation.
- Modifying an implementation and observing the result.
- Investigating why a particular implementation produces its behavior.

Do not require the learner to design or implement every part independently. The agent can handle mechanical or incidental implementation work so that the learner can focus on the important learning questions.

When the learning goal concerns how an existing piece of software is actually implemented, consult its source code, technical documentation, specifications, or other reliable references as needed.

Distinguish between:

- How the actual software works.
- How the learning project implements the mechanism.
- Which details have been simplified, omitted, or intentionally changed.
- Which details remain uncertain or have not been verified.

The learning implementation does not need to reproduce the actual software exactly. However, simplifications should not hide or misrepresent the mechanisms and implementation techniques being studied.

## Explaining Core Concepts

Identify the fundamental concepts, important mechanisms, and implementation decisions needed to understand each learning unit.

Explain them before the learner is expected to reason about the implementation or answer an understanding question.

When introducing an unfamiliar concept, explain the following where relevant.

- What it is and why it exists.
- How it works at a conceptual level.
- How it relates to other important concepts.
- What role it plays in the current learning unit.

When exploring design and implementation at L3 or L4, also explain the following where relevant to the learning objective.

- How the mechanism is represented and realized in software.
- What data structures, algorithms, or abstractions are involved.
- How data flows through the relevant components and operations.
- What important design and implementation decisions are made.
- Why a particular approach is used.
- What alternative approaches and trade-offs exist.
- How the learning implementation relates to the actual implementation.

Use concrete examples, comparisons, code snippets, or diagrams when they help make an abstract mechanism or implementation technique understandable.

Explain prerequisite concepts when they are necessary to understand the current topic.

Adapt the depth of the explanation to the learner's existing knowledge and the intended learning depth.

Avoid repeating concepts the learner has already demonstrated an understanding of, and avoid introducing details unrelated to the current learning objective.

Do not stop at a conceptual explanation when the learning objective concerns design or implementation.

Similarly, do not introduce detailed implementation explanations when the learning objective is limited to functionality or internal mechanisms.

Connect the explanation to the implementation and observed behavior. The learner should understand the relevant mechanism, how the implementation realizes it, and why the observed behavior occurs, to the intended depth.

## Explaining A Completed Learning Unit In Chat

Use the final chat response after an implementation or experiment to teach what the current unit was intended to reveal.

Write in the learner's language and make the explanation understandable on its own. Link to repository notes for deeper reading.

- Reconnect the result to the learning question and intended depth. Say what we can now observe or understand.
- Focus on new knowledge rather than repeating concepts the learner already understands.
- Walk through one concrete example. Show the starting point, what the code does, and the result. Use a small snippet or an input and output pair when it helps. Explain the decision in the code that produces the behavior.
- For L3 and L4 units, explain the important design decisions, processing flows, data structures, or algorithms that realize the mechanism.
- Explain relevant differences between the actual software and the learning implementation when they affect the learning objective.
- Point to one place to start reading, such as the assertion that demonstrates the behavior, the branch that decides it, or the function that implements the central operation. Explain what to look for there.
- Highlight transferable technical insights when they naturally arise from the learning unit.
- Report verification briefly and mention a limitation when it matters to the example.
- When the intended understanding has not yet been demonstrated, end with one focused understanding question and continue the dialogue according to the understanding check guidelines.

Match the depth to the unit. A small unit may need only a few paragraphs. If the unit introduces a new mechanism or implementation technique, spend more of the response on how it works.

Do not let implementation summaries, file lists, or verification results replace the learning explanation.

## Checking Understanding Before Moving On

At the end of a learning unit, check whether the learner has achieved its learning objective at the intended depth before advancing.

The purpose of an understanding check is to help the learner develop genuine understanding and become able to explain or apply what they have learned, not merely to answer a question or complete a procedural checkpoint.

Ground the understanding check in the code, test, experiment, or example from the unit. Focus on newly acquired knowledge rather than concepts the learner already understands.

### Adapting Checks To Learning Depth

Adapt the content and rigor of the understanding check to the intended depth.

- L1: Confirm that the learner understands the functionality or observable behavior. A brief confirmation may be sufficient, and an explicit question may be omitted when understanding is already evident.
- L2: Check whether the learner can explain the internal mechanism, how its components interact, and why it produces the observed behavior in their own words.
- L3: Check whether the learner can explain how the mechanism is realized in software, how data flows through the implementation, why relevant design or implementation decisions were made, and what trade-offs alternative approaches involve.
- L4: Check whether the learner can reason about concrete data structures, algorithms, processing steps, constraints, or implementation techniques, including their behavior under relevant changes or edge cases.

For example, a Git object storage learning unit might use the following questions.

- L1: What does a blob object represent?
- L2: Why does Git identify objects by their content?
- L3: How would you design the process that turns a file into a stored Git object?
- L4: How does the implementation separate and validate the header and content when reading a stored object?

Choose questions that match the learning objective. Do not ask questions at every level simply because the levels exist. Avoid requiring detailed explanations of simple, familiar, or incidental topics.

### Conducting An Understanding Check

Conduct understanding checks as an adaptive dialogue with the learner.

- Ask only one question at a time. Wait for the learner's response before asking another question. Avoid combining multiple independent questions into a single prompt.
- Evaluate the response against the learning objective and intended depth.
- Pay attention to the reasoning behind the answer, not just whether the conclusion is correct.
- Acknowledge what the learner understands correctly and identify any remaining ambiguities, misconceptions, or knowledge gaps.
- Ask focused follow-up questions when the explanation is incomplete, ambiguous, incorrect, or does not demonstrate the intended depth.
- Address misunderstandings and knowledge gaps through explanations, examples, or experiments, then revisit the relevant understanding when necessary.
- Continue until the learner has demonstrated sufficient understanding at the intended depth.

Do not assume that answering one question correctly means the entire learning objective has been achieved. Conversely, do not require additional questions when a single response already demonstrates sufficient understanding.

The number of questions is not a completion criterion. Adjust the length and depth of the dialogue based on the learner's responses, existing knowledge, and learning objective.

An explanation or demonstration the learner already gave during the discussion counts. Do not require a separate question when the learner has already demonstrated the intended understanding.

### Demonstrating Understanding

Understanding can be demonstrated through activities such as:

- Explaining a mechanism or implementation approach in the learner's own words.
- Explaining why a particular behavior occurs or why an implementation decision was made.
- Predicting the result of a changed input or condition.
- Tracing a relevant section of code or explaining how data changes during processing.
- Proposing an implementation approach.
- Comparing alternative designs and explaining their trade-offs.
- Modifying an implementation and explaining the resulting behavior.

Avoid questions that can be answered merely by repeating the preceding explanation. When appropriate, introduce a different example, input, or condition that requires the learner to apply their understanding.

For example, after showing how a `p` stays in place when its text changes, ask what happens to the original node if the `p` changes to a `section`, and why.

A sentence or two may be enough for a focused understanding check. More detailed reasoning may be appropriate for a deeper learning objective. Evaluate the substance of the explanation rather than its length or formality.

### Handling Knowledge Gaps

Before asking an understanding question, make sure the fundamental concepts, mechanisms, and implementation details needed to answer it have been explained or are already understood by the learner.

Do not assume familiarity with unexplained technical terms or mechanisms. If the learner struggles because of missing prerequisite knowledge, pause the understanding check, explain the missing concepts, and revisit the question.

When part of the learner's explanation is unclear, work through that part with a small example and invite the learner to reason about it again. Avoid repeatedly asking the same question without addressing the source of the misunderstanding.

When the learner raises a related conceptual or implementation question, address it before advancing to the next learning unit.

If the discussion reveals that the intended depth is too shallow or unnecessarily detailed, revisit the learning objective with the learner and adjust the depth accordingly.

Group mechanical tasks such as setup and renaming into the learning unit they support. Do not require separate understanding checks for tasks that do not introduce meaningful learning material.

A request to move on while the check is pending is a cue to continue the understanding check first. Once sufficient understanding has been demonstrated, conclude the check without unnecessary additional questions.

## Completion Criteria

Mark a learning unit or milestone complete when its planned result is observable and the learner has demonstrated the intended understanding.

Completion should be evaluated against the agreed learning objective and depth, not against the completeness of the implementation.

Use these criteria to decide when the main learning path is complete.

- The agreed learning goals have been met at their intended depths.
- The important mechanisms, design decisions, or implementation techniques are visible in code or examples.
- The project has tests or reproducible examples for the important behavior.
- The learner can explain the relevant functionality, mechanisms, design, or implementation in their own words at the intended depth.
- The learner has acquired meaningful knowledge or technical insights beyond what they already understood before the project.
- The roadmap records what was completed, what was learned, and what remains optional.
- Relevant limitations and differences from the actual software are documented.

Reflect on the following questions with the learner when completing the main learning path.

- What can the learner now explain that they could not explain before?
- What new mechanisms, design approaches, or implementation techniques have they learned?
- What existing assumptions or understanding have changed?
- What knowledge could be applied to other software or technical problems?
- What questions remain unanswered?

The project does not need to implement every feature or explore every implementation detail to be considered complete.

Once the main path is complete, use a specific learning question to choose any follow-up. Avoid extending the project solely to increase implementation completeness.
