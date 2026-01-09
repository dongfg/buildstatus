FROM docker.cnb.cool/dongfg/devcontainers/node

RUN code-server --install-extension biomejs.biome \
  && code-server --install-extension bradlc.vscode-tailwindcss \
  && code-server --install-extension EditorConfig.EditorConfig \
  && echo done

ENV NEXT_TELEMETRY_DISABLED=1