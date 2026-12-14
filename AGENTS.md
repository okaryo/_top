# Working on _top

Follow [LEARNING_PROJECT.md](LEARNING_PROJECT.md) for the learning workflow and [ROADMAP.md](ROADMAP.md) for the agreed scope, depths, and current learning unit.

- Write repository files in English. Use the learner’s language for the discussion.
- Start with direct observation of a Linux `/proc` entry. Connect each displayed field to its source, and explain the units and observation interval when they affect its meaning.
- Keep the relevant `/proc` reads, parsing, and CPU calculation visible in Go. Use the standard library where it can express the mechanism clearly.
- Use Linux for live observations. Sample `/proc` contents can support parsing examples on other hosts. Record which kind of verification was performed.
- When comparing with Linux `top`, identify the implementation consulted and check its measurement conventions before claiming that numbers are comparable.
