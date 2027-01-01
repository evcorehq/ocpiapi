#!/usr/bin/env bats
#
# Tests of proto-check.sh, which checks the protos and their Go code in CI.

setup() {
  load proto-fixture
  SCRIPT="${BATS_TEST_DIRNAME}/proto-check.sh"
  make_repository
}

# Changes the proto in a commit with the message.
change_proto() {
  echo "// changed" >>proto/api.proto
  git commit --quiet --all --message "$1"
}

@test "generated code that is up to date passes" {
  run bash "${SCRIPT}"
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"up to date"*"skipping buf breaking"* ]]
}

@test "generated code that is stale fails" {
  echo "package api // new" >"${GENERATED}/api/api.pb.go"

  run bash "${SCRIPT}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"is not up to date"* ]]
}

@test "the check does not change the Git index" {
  echo "text" >staged
  git add staged
  echo "text" >untracked
  before="$(git status --porcelain)"

  run bash "${SCRIPT}"
  [ "${status}" -eq 0 ]
  [ "$(git status --porcelain)" = "${before}" ]
}

@test "a base that does not exist fails" {
  run bash "${SCRIPT}" missing
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"There is no commit missing"* ]]
}

@test "a base without protos skips buf breaking" {
  BUF_BREAKING=100 run bash "${SCRIPT}" empty
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"has no .proto files"* ]]
}

@test "a change that breaks nothing passes" {
  run bash "${SCRIPT}" base
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"No breaking change"* ]]
}

@test "another failure of buf breaking fails, also when a commit declares it" {
  change_proto "feat!: change the API"

  BUF_BREAKING=1 run bash "${SCRIPT}" base
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"buf could not compare"* ]]
}

@test "a breaking change that no commit declares fails" {
  change_proto "feat: change the API"

  BUF_BREAKING=100 run bash "${SCRIPT}" base
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"no commit declares it"* ]]
}

@test "a breaking change declared in the subject passes" {
  change_proto "feat(api)!: change the API"

  BUF_BREAKING=100 run bash "${SCRIPT}" base
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"declared as breaking"* ]]
}

@test "a breaking change declared in the footer passes" {
  change_proto $'feat: change the API\n\nBREAKING CHANGE: a field is gone'

  BUF_BREAKING=100 run bash "${SCRIPT}" base
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"declared as breaking"* ]]
}
