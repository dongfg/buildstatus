#!/usr/bin/env sh

# 计算版本号
VERSION=$(cat $(sort cache.by) | sha256sum | awk '{print $1}')
CACHE_IMAGE="${CNB_DOCKER_REGISTRY}/${CNB_REPO_SLUG_LOWERCASE}/cache:${VERSION}"
CACHE_IMAGE_LATEST="${CNB_DOCKER_REGISTRY}/${CNB_REPO_SLUG_LOWERCASE}/cache:latest"

# docker pull 判断镜像是否存在，存在则跳过
if docker pull "${CACHE_IMAGE}" >/dev/null 2>&1; then
  echo "==> Cache image exists, skipping..."
else
  echo "==> Cache image not found, will need to rebuild."
  # 判断最新镜像是否存在，作基础镜像用
  if docker pull "${CACHE_IMAGE_LATEST}" >/dev/null 2>&1; then
    docker build --build-arg BASE_IMAGE=${CACHE_IMAGE_LATEST} -t ${CACHE_IMAGE} . -f cache.dockerfile
  else
    docker build -t ${CACHE_IMAGE} . -f cache.dockerfile
  fi
  docker push ${CACHE_IMAGE}
  docker tag ${CACHE_IMAGE} ${CACHE_IMAGE_LATEST}
  docker push ${CACHE_IMAGE_LATEST}
fi
echo "##[set-output name=${CACHE_IMAGE}]"