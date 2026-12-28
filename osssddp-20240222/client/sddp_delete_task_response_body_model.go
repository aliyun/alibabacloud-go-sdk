// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpDeleteTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDeleted(v bool) *SddpDeleteTaskResponseBody
	GetDeleted() *bool
	SetRequestId(v string) *SddpDeleteTaskResponseBody
	GetRequestId() *string
}

type SddpDeleteTaskResponseBody struct {
	// Indicates whether the deletion request is processed. A value of true indicates that the corresponding task is deleted or did not exist.
	Deleted *bool `json:"Deleted,omitempty" xml:"Deleted,omitempty"`
	// The unique ID of the request. You can use this ID to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SddpDeleteTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpDeleteTaskResponseBody) GoString() string {
	return s.String()
}

func (s *SddpDeleteTaskResponseBody) GetDeleted() *bool {
	return s.Deleted
}

func (s *SddpDeleteTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpDeleteTaskResponseBody) SetDeleted(v bool) *SddpDeleteTaskResponseBody {
	s.Deleted = &v
	return s
}

func (s *SddpDeleteTaskResponseBody) SetRequestId(v string) *SddpDeleteTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpDeleteTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
