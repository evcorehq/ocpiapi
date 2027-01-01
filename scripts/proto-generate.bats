#!/usr/bin/env bats
#
# Tests of proto-generate.sh, which replaces the Go code of the protos.

setup() {
  load proto-fixture
  SCRIPT="${BATS_TEST_DIRNAME}/proto-generate.sh"
  make_repository
}

@test "the new code replaces the old code" {
  echo "package api // new" >"${GENERATED}/api/api.pb.go"

  run bash "${SCRIPT}"
  [ "${status}" -eq 0 ]
  [ "$(cat api/api.pb.go)" = "package api // new" ]
}

@test "the code of a proto that is gone is removed" {
  echo "package api" >api/old.pb.go

  run bash "${SCRIPT}"
  [ "${status}" -eq 0 ]
  [ ! -e api/old.pb.go ]
}

@test "a failure of buf keeps the old code" {
  BUF_GENERATE=1 run bash "${SCRIPT}"
  [ "${status}" -eq 1 ]
  [ -z "$(git status --porcelain)" ]
}

@test "the package comment of the gateway is removed" {
  run bash "${SCRIPT}"
  [ "${status}" -eq 0 ]
  [ "$(cat api/api.pb.gw.go)" = "package api" ]
  [ ! -e api/api.pb.gw.go.bak ]
}

@test "the generated code of a dependency in vendor stays" {
  mkdir -p vendor/other
  echo "package other" >vendor/other/other.pb.go

  run bash "${SCRIPT}"
  [ "${status}" -eq 0 ]
  [ -e vendor/other/other.pb.go ]
}
