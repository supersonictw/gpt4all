#!/usr/bin/env bash
# Builds the llama.cpp static libraries required by the cgo inference bridge.
# Run once after cloning (and after updating the submodule):
#
#   git submodule update --init --recursive
#   ./scripts/build-llama.sh
#
# Requires: cmake >= 3.22, a C++ compiler, OpenMP (libgomp).
set -euo pipefail

cd "$(dirname "$0")/../third_party/llama.cpp"

JOBS="${JOBS:-2}" # keep parallelism low; ggml-cpu translation units are memory-hungry

cmake -B build \
  -DBUILD_SHARED_LIBS=OFF \
  -DLLAMA_CURL=OFF \
  -DLLAMA_BUILD_TESTS=OFF \
  -DLLAMA_BUILD_EXAMPLES=OFF \
  -DLLAMA_BUILD_SERVER=OFF \
  -DCMAKE_BUILD_TYPE=Release \
  .

cmake --build build -j"$JOBS"

echo "llama.cpp static libraries ready:"
ls build/src/libllama.a build/ggml/src/libggml*.a
