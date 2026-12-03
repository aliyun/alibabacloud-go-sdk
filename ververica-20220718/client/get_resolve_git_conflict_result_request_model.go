// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetResolveGitConflictResultRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetResolveGitConflictResultRequest struct {
}

func (s GetResolveGitConflictResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetResolveGitConflictResultRequest) GoString() string {
	return s.String()
}

func (s *GetResolveGitConflictResultRequest) Validate() error {
	return dara.Validate(s)
}
