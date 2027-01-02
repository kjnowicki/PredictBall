# Graphify

Graphify maps PredictBall's Go backend and Angular frontend so you can trace cross-file relationships. The repository includes a project-scoped Graphify skill in .agents/skills/graphify for assistants that read that directory. The command-line workflow works independently of the assistant.

## Install and build

From the repository root, using [uv](https://docs.astral.sh/uv/getting-started/installation/):

~~~sh
uv tool install --python 3.13 graphifyy==0.9.129
graphify update .
~~~

Open graphify-out/graph.html in a browser or start with these commands:

~~~sh
graphify query "How does a prediction flow from Angular to the Go API?"
graphify outline api/handlers/handlers.go
~~~

Run the update command again after pulling or switching branches if you need a graph for the new checkout. The default update uses local AST parsing and requires no API key. It maps code. The optional semantic workflow in the Graphify skill can also process documents or media and uses the configured model.

The repository tracks the skill and .graphifyignore. It ignores graphify-out/ so each checkout can generate artifacts and caches locally. No Git hooks are needed.

[Upstream Graphify documentation](https://github.com/Graphify-Labs/graphify)
