Brightloom's release job asks one function which version to deploy. It runs
without anybody watching, and nothing tests it.

The function is in `release.go`, and it is right. Do not change it. Write the
tests that would notice if somebody broke it.

## What `Newest` does

`Newest(ctx, source, options)` returns the newest version among the tags that
`source.Tags(ctx)` lists, written as the tag is.

- A version tag is `vMAJOR.MINOR.PATCH`, such as `v2.10.0`, or a release
  candidate of one: `vMAJOR.MINOR.PATCH-rc.N`.
- MAJOR, MINOR and PATCH are whole numbers without leading zeros. N is a whole
  number from 1, without leading zeros. No number has more than nine digits.
- Every other tag is ignored, such as `latest`, `2.0.0`, `v2.0` or
  `v2.0.0-beta`.
- Versions are ordered by MAJOR, then MINOR, then PATCH, each as a number.
- A candidate is older than the release it leads to: `v2.0.0-rc.4` is older
  than `v2.0.0`. Of two candidates for one version, the higher N is newer.
- Candidates are chosen only when `options.Candidates` is true.
- When no tag may be chosen, it returns `""` and `ErrNoVersion`.
- When the tags cannot be listed, it returns `""` and an error that wraps what
  `source` returned, so that `errors.Is` finds it.

## Writing the tests

`release_test.go` gives you a fake source and one test. With Go installed, run
`go test` in this folder.

Your tests have to pass on this code, and on other code that does the same in
another way. So test what `Newest` does, not how it does it.
