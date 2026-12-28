// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpCreateTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v int64) *SddpCreateTaskResponseBody
	GetContent() *int64
	SetRequestId(v string) *SddpCreateTaskResponseBody
	GetRequestId() *string
}

type SddpCreateTaskResponseBody struct {
	// The ID of the detection task returned after the task is created. If the task already exists, the ID of the existing task is returned.
	//
	// example:
	//
	// 452801
	Content *int64 `json:"Content,omitempty" xml:"Content,omitempty"`
	// The unique identifier of the request. You can use this ID to query the call history.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SddpCreateTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpCreateTaskResponseBody) GoString() string {
	return s.String()
}

func (s *SddpCreateTaskResponseBody) GetContent() *int64 {
	return s.Content
}

func (s *SddpCreateTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpCreateTaskResponseBody) SetContent(v int64) *SddpCreateTaskResponseBody {
	s.Content = &v
	return s
}

func (s *SddpCreateTaskResponseBody) SetRequestId(v string) *SddpCreateTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpCreateTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
