// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGitMergeRequestResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *CreateGitMergeRequestResponseBody
	GetId() *string
	SetRequestId(v string) *CreateGitMergeRequestResponseBody
	GetRequestId() *string
}

type CreateGitMergeRequestResponseBody struct {
	// The new resource identifier.
	//
	// example:
	//
	// example
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The request identifier.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateGitMergeRequestResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateGitMergeRequestResponseBody) GoString() string {
	return s.String()
}

func (s *CreateGitMergeRequestResponseBody) GetId() *string {
	return s.Id
}

func (s *CreateGitMergeRequestResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateGitMergeRequestResponseBody) SetId(v string) *CreateGitMergeRequestResponseBody {
	s.Id = &v
	return s
}

func (s *CreateGitMergeRequestResponseBody) SetRequestId(v string) *CreateGitMergeRequestResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateGitMergeRequestResponseBody) Validate() error {
	return dara.Validate(s)
}
