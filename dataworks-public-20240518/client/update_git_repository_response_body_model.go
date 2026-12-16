// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGitRepositoryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateGitRepositoryResponseBody
	GetRequestId() *string
}

type UpdateGitRepositoryResponseBody struct {
	// The request identifier.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateGitRepositoryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateGitRepositoryResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateGitRepositoryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateGitRepositoryResponseBody) SetRequestId(v string) *UpdateGitRepositoryResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateGitRepositoryResponseBody) Validate() error {
	return dara.Validate(s)
}
