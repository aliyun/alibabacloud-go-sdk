// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGitRepositoryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteGitRepositoryResponseBody
	GetRequestId() *string
}

type DeleteGitRepositoryResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteGitRepositoryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteGitRepositoryResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteGitRepositoryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteGitRepositoryResponseBody) SetRequestId(v string) *DeleteGitRepositoryResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteGitRepositoryResponseBody) Validate() error {
	return dara.Validate(s)
}
