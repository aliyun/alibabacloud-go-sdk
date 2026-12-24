// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpUpdateTaskStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *SddpUpdateTaskStatusResponseBody
	GetRequestId() *string
	SetUpdated(v bool) *SddpUpdateTaskStatusResponseBody
	GetUpdated() *bool
}

type SddpUpdateTaskStatusResponseBody struct {
	// The unique identifier of the request. You can use the ID to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the task status has been updated. A value of true indicates that the request was successfully processed.
	Updated *bool `json:"Updated,omitempty" xml:"Updated,omitempty"`
}

func (s SddpUpdateTaskStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpUpdateTaskStatusResponseBody) GoString() string {
	return s.String()
}

func (s *SddpUpdateTaskStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpUpdateTaskStatusResponseBody) GetUpdated() *bool {
	return s.Updated
}

func (s *SddpUpdateTaskStatusResponseBody) SetRequestId(v string) *SddpUpdateTaskStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpUpdateTaskStatusResponseBody) SetUpdated(v bool) *SddpUpdateTaskStatusResponseBody {
	s.Updated = &v
	return s
}

func (s *SddpUpdateTaskStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
