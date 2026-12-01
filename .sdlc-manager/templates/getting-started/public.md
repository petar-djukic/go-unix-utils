Cloning this repository is the first step. To work in it, install agent-kernel, the engine, and sdlc-manager, the release whose profiles this repository vendors in .sdlc-manager. Neither installs from a public repository, so a maintainer of the program gives you access to both; then get the program's other repositories and the skills:

```bash
agent-kernel --profile .sdlc-manager/agents/setup/profile.yaml --core-root .sdlc-manager/agent-core --directory .
```

agent-kernel must be on your `PATH`.
