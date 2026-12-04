package gitx

import "errors"

// Sentinel errors returned by Runner operations. Callers select behavior with
// errors.Is.
var (
	ErrNotMerged    = errors.New("branch not fully merged")
	ErrCheckedOut   = errors.New("branch checked out")
	ErrLocked       = errors.New("branch lock contention")
	ErrDeleteFailed = errors.New("branch deletion failed")
	ErrResolve      = errors.New("resolve ref failed")
	ErrNoRemotes    = errors.New("no remotes in this repository")
)
