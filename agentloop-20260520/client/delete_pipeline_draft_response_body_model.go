// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeletePipelineDraftResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDeleted(v bool) *DeletePipelineDraftResponseBody
	GetDeleted() *bool
	SetRequestId(v string) *DeletePipelineDraftResponseBody
	GetRequestId() *string
}

type DeletePipelineDraftResponseBody struct {
	// Indicates whether a record was actually deleted. A value of true indicates that the record was deleted. A value of false indicates that the draft did not originally exist.
	//
	// example:
	//
	// true
	Deleted *bool `json:"deleted,omitempty" xml:"deleted,omitempty"`
	// The request ID used to trace the call.
	//
	// example:
	//
	// 9ACFB10A-1B2C-4D4E-8F60-0123456789AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeletePipelineDraftResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeletePipelineDraftResponseBody) GoString() string {
	return s.String()
}

func (s *DeletePipelineDraftResponseBody) GetDeleted() *bool {
	return s.Deleted
}

func (s *DeletePipelineDraftResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeletePipelineDraftResponseBody) SetDeleted(v bool) *DeletePipelineDraftResponseBody {
	s.Deleted = &v
	return s
}

func (s *DeletePipelineDraftResponseBody) SetRequestId(v string) *DeletePipelineDraftResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeletePipelineDraftResponseBody) Validate() error {
	return dara.Validate(s)
}
