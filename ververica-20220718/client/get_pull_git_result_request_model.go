// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPullGitResultRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetPullGitResultRequest struct {
}

func (s GetPullGitResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPullGitResultRequest) GoString() string {
	return s.String()
}

func (s *GetPullGitResultRequest) Validate() error {
	return dara.Validate(s)
}
