package redis

import "errors"

var (
	ErrVoteTimeExpired = errors.New("vote time expired")
	ErrVoteDuplicate   = errors.New("vote duplicate")
)
