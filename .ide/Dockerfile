FROM docker.cnb.cool/dongfg/devcontainers/node

ARG GO_VERSION=1.24.10
ARG GO_DOWNLOAD_URL=https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz

RUN wget -q ${GO_DOWNLOAD_URL} -O go.tar.gz \
    && tar -C /usr/local -xzf go.tar.gz \
    && rm -f go.tar.gz

ENV GOROOT=/usr/local/go
ENV GOPATH=/go
ENV PATH=$PATH:$GOROOT/bin:$GOPATH/bin

RUN code-server --install-extension biomejs.biome \
  && code-server --install-extension bradlc.vscode-tailwindcss \
  && code-server --install-extension EditorConfig.EditorConfig \
  && code-server --install-extension golang.go \
  && zsh -c "source ~/.zshrc && npm install -g @tencent-ai/codebuddy-code"

ENV NEXT_TELEMETRY_DISABLED=1