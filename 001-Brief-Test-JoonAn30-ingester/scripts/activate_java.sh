#!/usr/bin/env bash
if [ -n "${CONDA_PREFIX:-}" ] && [ -d "${CONDA_PREFIX}/lib/jvm/bin" ]; then
  export JAVA_HOME="${CONDA_PREFIX}/lib/jvm"
  case ":${PATH}:" in
    *":${JAVA_HOME}/bin:"*) ;;
    *) export PATH="${JAVA_HOME}/bin:${PATH}" ;;
  esac
fi
