// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitStatusResultRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetGitStatusResultRequest struct {
}

func (s GetGitStatusResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGitStatusResultRequest) GoString() string {
	return s.String()
}

func (s *GetGitStatusResultRequest) Validate() error {
	return dara.Validate(s)
}
