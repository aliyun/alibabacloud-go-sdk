// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitStatusAsyncRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetGitStatusAsyncRequest struct {
}

func (s GetGitStatusAsyncRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGitStatusAsyncRequest) GoString() string {
	return s.String()
}

func (s *GetGitStatusAsyncRequest) Validate() error {
	return dara.Validate(s)
}
