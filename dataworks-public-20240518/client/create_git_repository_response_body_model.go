// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGitRepositoryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *CreateGitRepositoryResponseBody
	GetId() *string
	SetRequestId(v string) *CreateGitRepositoryResponseBody
	GetRequestId() *string
}

type CreateGitRepositoryResponseBody struct {
	// The ID of the newly created resource.
	//
	// example:
	//
	// example
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The request ID.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateGitRepositoryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateGitRepositoryResponseBody) GoString() string {
	return s.String()
}

func (s *CreateGitRepositoryResponseBody) GetId() *string {
	return s.Id
}

func (s *CreateGitRepositoryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateGitRepositoryResponseBody) SetId(v string) *CreateGitRepositoryResponseBody {
	s.Id = &v
	return s
}

func (s *CreateGitRepositoryResponseBody) SetRequestId(v string) *CreateGitRepositoryResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateGitRepositoryResponseBody) Validate() error {
	return dara.Validate(s)
}
