// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAsyncExportInventoryAssetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *AsyncExportInventoryAssetResponseBodyData) *AsyncExportInventoryAssetResponseBody
	GetData() *AsyncExportInventoryAssetResponseBodyData
	SetErrorCode(v string) *AsyncExportInventoryAssetResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *AsyncExportInventoryAssetResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *AsyncExportInventoryAssetResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AsyncExportInventoryAssetResponseBody
	GetSuccess() *bool
}

type AsyncExportInventoryAssetResponseBody struct {
	// Indicates whether the call is successful.
	Data *AsyncExportInventoryAssetResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s AsyncExportInventoryAssetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AsyncExportInventoryAssetResponseBody) GoString() string {
	return s.String()
}

func (s *AsyncExportInventoryAssetResponseBody) GetData() *AsyncExportInventoryAssetResponseBodyData {
	return s.Data
}

func (s *AsyncExportInventoryAssetResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *AsyncExportInventoryAssetResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *AsyncExportInventoryAssetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AsyncExportInventoryAssetResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AsyncExportInventoryAssetResponseBody) SetData(v *AsyncExportInventoryAssetResponseBodyData) *AsyncExportInventoryAssetResponseBody {
	s.Data = v
	return s
}

func (s *AsyncExportInventoryAssetResponseBody) SetErrorCode(v string) *AsyncExportInventoryAssetResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *AsyncExportInventoryAssetResponseBody) SetErrorMessage(v string) *AsyncExportInventoryAssetResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *AsyncExportInventoryAssetResponseBody) SetRequestId(v string) *AsyncExportInventoryAssetResponseBody {
	s.RequestId = &v
	return s
}

func (s *AsyncExportInventoryAssetResponseBody) SetSuccess(v bool) *AsyncExportInventoryAssetResponseBody {
	s.Success = &v
	return s
}

func (s *AsyncExportInventoryAssetResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AsyncExportInventoryAssetResponseBodyData struct {
	// The ID of the asynchronous export task, which is used to poll the task status by calling GetInventoryExportTaskStatus.
	//
	// example:
	//
	// 3b5ab724e92f4a0ba890c95fc459636f
	ExportTaskId *int64 `json:"ExportTaskId,omitempty" xml:"ExportTaskId,omitempty"`
	// The recommended file name.
	//
	// example:
	//
	// /crm-order-biz%3Bsrc%3Bmain%3Bresources%3Bmybatis%3Bmappers%3Brrscrm%3BOrderOutCountMapper.xml
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The status of the task. The value is RUNNING when the task is successfully submitted.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s AsyncExportInventoryAssetResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s AsyncExportInventoryAssetResponseBodyData) GoString() string {
	return s.String()
}

func (s *AsyncExportInventoryAssetResponseBodyData) GetExportTaskId() *int64 {
	return s.ExportTaskId
}

func (s *AsyncExportInventoryAssetResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *AsyncExportInventoryAssetResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *AsyncExportInventoryAssetResponseBodyData) SetExportTaskId(v int64) *AsyncExportInventoryAssetResponseBodyData {
	s.ExportTaskId = &v
	return s
}

func (s *AsyncExportInventoryAssetResponseBodyData) SetFileName(v string) *AsyncExportInventoryAssetResponseBodyData {
	s.FileName = &v
	return s
}

func (s *AsyncExportInventoryAssetResponseBodyData) SetStatus(v string) *AsyncExportInventoryAssetResponseBodyData {
	s.Status = &v
	return s
}

func (s *AsyncExportInventoryAssetResponseBodyData) Validate() error {
	return dara.Validate(s)
}
