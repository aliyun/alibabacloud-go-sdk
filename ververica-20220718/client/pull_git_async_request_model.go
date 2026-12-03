// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPullGitAsyncRequest interface {
	dara.Model
	String() string
	GoString() string
}

type PullGitAsyncRequest struct {
}

func (s PullGitAsyncRequest) String() string {
	return dara.Prettify(s)
}

func (s PullGitAsyncRequest) GoString() string {
	return s.String()
}

func (s *PullGitAsyncRequest) Validate() error {
	return dara.Validate(s)
}
