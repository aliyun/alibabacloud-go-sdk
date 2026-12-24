// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpModifyTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v int64) *SddpModifyTaskResponseBody
	GetContent() *int64
	SetRequestId(v string) *SddpModifyTaskResponseBody
	GetRequestId() *string
}

type SddpModifyTaskResponseBody struct {
	// The ID of the successfully modified identification task.
	//
	// example:
	//
	// 452801
	Content *int64 `json:"Content,omitempty" xml:"Content,omitempty"`
	// The unique identifier of the request. You can use this ID to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SddpModifyTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpModifyTaskResponseBody) GoString() string {
	return s.String()
}

func (s *SddpModifyTaskResponseBody) GetContent() *int64 {
	return s.Content
}

func (s *SddpModifyTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpModifyTaskResponseBody) SetContent(v int64) *SddpModifyTaskResponseBody {
	s.Content = &v
	return s
}

func (s *SddpModifyTaskResponseBody) SetRequestId(v string) *SddpModifyTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpModifyTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
