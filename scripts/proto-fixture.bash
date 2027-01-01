# A throwaway repository with one proto and a buf that only copies files, for
# the tests of proto-check.sh and proto-generate.sh.

# Makes the repository and changes into it.
#
# The buf of the tests reads two variables: BUF_GENERATE is the exit code of
# "buf generate", and BUF_BREAKING that of "buf breaking". "buf generate"
# writes the files of ${GENERATED}.
make_repository() {
  export GENERATED="${BATS_TEST_TMPDIR}/generated"
  export BUF_GENERATE=0 BUF_BREAKING=0
  mkdir -p "${BATS_TEST_TMPDIR}/bin" "${GENERATED}/api"

  cat >"${BATS_TEST_TMPDIR}/bin/buf" <<'BUF'
#!/usr/bin/env bash
case "$1" in
  generate)
    ((BUF_GENERATE == 0)) || exit "${BUF_GENERATE}"
    cp -R "${GENERATED}/." "$3"
    ;;
  breaking) exit "${BUF_BREAKING}" ;;
esac
BUF
  chmod +x "${BATS_TEST_TMPDIR}/bin/buf"
  PATH="${BATS_TEST_TMPDIR}/bin:${PATH}"

  echo "package api" >"${GENERATED}/api/api.pb.go"
  printf '/*\nPackage api is a proxy.\n*/\npackage api\n' \
    >"${GENERATED}/api/api.pb.gw.go"

  git init --quiet "${BATS_TEST_TMPDIR}/repository"
  cd "${BATS_TEST_TMPDIR}/repository" || return
  git config user.name "Test"
  git config user.email "test@example.com"
  git config commit.gpgsign false
  git config tag.gpgsign false
  git commit --quiet --allow-empty --message "chore: start"
  git tag empty

  mkdir -p proto api
  echo 'syntax = "proto3";' >proto/api.proto
  echo "package api" | tee api/api.pb.go >api/api.pb.gw.go
  git add --all
  git commit --quiet --message "feat: add the API"
  git tag base
}
