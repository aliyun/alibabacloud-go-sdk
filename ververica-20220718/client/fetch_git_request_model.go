// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFetchGitRequest interface {
	dara.Model
	String() string
	GoString() string
}

type FetchGitRequest struct {
}

func (s FetchGitRequest) String() string {
	return dara.Prettify(s)
}

func (s FetchGitRequest) GoString() string {
	return s.String()
}

func (s *FetchGitRequest) Validate() error {
	return dara.Validate(s)
}
