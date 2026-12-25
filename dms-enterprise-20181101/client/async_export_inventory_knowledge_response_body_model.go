// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAsyncExportInventoryKnowledgeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *AsyncExportInventoryKnowledgeResponseBodyData) *AsyncExportInventoryKnowledgeResponseBody
	GetData() *AsyncExportInventoryKnowledgeResponseBodyData
	SetErrorCode(v string) *AsyncExportInventoryKnowledgeResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *AsyncExportInventoryKnowledgeResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *AsyncExportInventoryKnowledgeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AsyncExportInventoryKnowledgeResponseBody
	GetSuccess() *bool
}

type AsyncExportInventoryKnowledgeResponseBody struct {
	// The ID of the inventory task.
	Data *AsyncExportInventoryKnowledgeResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 0C1CB646-1DE4-4AD0-B4A4-7D47DD52E931
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s AsyncExportInventoryKnowledgeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AsyncExportInventoryKnowledgeResponseBody) GoString() string {
	return s.String()
}

func (s *AsyncExportInventoryKnowledgeResponseBody) GetData() *AsyncExportInventoryKnowledgeResponseBodyData {
	return s.Data
}

func (s *AsyncExportInventoryKnowledgeResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *AsyncExportInventoryKnowledgeResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *AsyncExportInventoryKnowledgeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AsyncExportInventoryKnowledgeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AsyncExportInventoryKnowledgeResponseBody) SetData(v *AsyncExportInventoryKnowledgeResponseBodyData) *AsyncExportInventoryKnowledgeResponseBody {
	s.Data = v
	return s
}

func (s *AsyncExportInventoryKnowledgeResponseBody) SetErrorCode(v string) *AsyncExportInventoryKnowledgeResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeResponseBody) SetErrorMessage(v string) *AsyncExportInventoryKnowledgeResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeResponseBody) SetRequestId(v string) *AsyncExportInventoryKnowledgeResponseBody {
	s.RequestId = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeResponseBody) SetSuccess(v bool) *AsyncExportInventoryKnowledgeResponseBody {
	s.Success = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AsyncExportInventoryKnowledgeResponseBodyData struct {
	// The ID of the asynchronous export task, which is used to poll the task status by calling GetInventoryExportTaskStatus.
	//
	// example:
	//
	// 4b3a9729-bf4f-4a5f-ad34-579f06e45cc9
	ExportTaskId *int64 `json:"ExportTaskId,omitempty" xml:"ExportTaskId,omitempty"`
	// The recommended file name.
	//
	// example:
	//
	// insert.sql
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The status of the task. The value is RUNNING when the task is successfully submitted.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s AsyncExportInventoryKnowledgeResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s AsyncExportInventoryKnowledgeResponseBodyData) GoString() string {
	return s.String()
}

func (s *AsyncExportInventoryKnowledgeResponseBodyData) GetExportTaskId() *int64 {
	return s.ExportTaskId
}

func (s *AsyncExportInventoryKnowledgeResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *AsyncExportInventoryKnowledgeResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *AsyncExportInventoryKnowledgeResponseBodyData) SetExportTaskId(v int64) *AsyncExportInventoryKnowledgeResponseBodyData {
	s.ExportTaskId = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeResponseBodyData) SetFileName(v string) *AsyncExportInventoryKnowledgeResponseBodyData {
	s.FileName = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeResponseBodyData) SetStatus(v string) *AsyncExportInventoryKnowledgeResponseBodyData {
	s.Status = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeResponseBodyData) Validate() error {
	return dara.Validate(s)
}
