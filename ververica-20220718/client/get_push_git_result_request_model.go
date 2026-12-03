// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPushGitResultRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetPushGitResultRequest struct {
}

func (s GetPushGitResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPushGitResultRequest) GoString() string {
	return s.String()
}

func (s *GetPushGitResultRequest) Validate() error {
	return dara.Validate(s)
}
