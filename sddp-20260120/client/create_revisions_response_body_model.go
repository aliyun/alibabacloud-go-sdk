// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRevisionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateRevisionsResponseBody
	GetRequestId() *string
}

type CreateRevisionsResponseBody struct {
	// The request ID, which can be used to locate and troubleshoot request issues.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateRevisionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateRevisionsResponseBody) GoString() string {
	return s.String()
}

func (s *CreateRevisionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateRevisionsResponseBody) SetRequestId(v string) *CreateRevisionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateRevisionsResponseBody) Validate() error {
	return dara.Validate(s)
}
