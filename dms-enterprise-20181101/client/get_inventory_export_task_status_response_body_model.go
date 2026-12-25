// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInventoryExportTaskStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetInventoryExportTaskStatusResponseBodyData) *GetInventoryExportTaskStatusResponseBody
	GetData() *GetInventoryExportTaskStatusResponseBodyData
	SetErrorCode(v string) *GetInventoryExportTaskStatusResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetInventoryExportTaskStatusResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *GetInventoryExportTaskStatusResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetInventoryExportTaskStatusResponseBody
	GetSuccess() *bool
}

type GetInventoryExportTaskStatusResponseBody struct {
	// The paginated results of table assets.
	Data *GetInventoryExportTaskStatusResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s GetInventoryExportTaskStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetInventoryExportTaskStatusResponseBody) GoString() string {
	return s.String()
}

func (s *GetInventoryExportTaskStatusResponseBody) GetData() *GetInventoryExportTaskStatusResponseBodyData {
	return s.Data
}

func (s *GetInventoryExportTaskStatusResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetInventoryExportTaskStatusResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetInventoryExportTaskStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetInventoryExportTaskStatusResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetInventoryExportTaskStatusResponseBody) SetData(v *GetInventoryExportTaskStatusResponseBodyData) *GetInventoryExportTaskStatusResponseBody {
	s.Data = v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBody) SetErrorCode(v string) *GetInventoryExportTaskStatusResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBody) SetErrorMessage(v string) *GetInventoryExportTaskStatusResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBody) SetRequestId(v string) *GetInventoryExportTaskStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBody) SetSuccess(v bool) *GetInventoryExportTaskStatusResponseBody {
	s.Success = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetInventoryExportTaskStatusResponseBodyData struct {
	// The temporary download URL for the XLSX file. This parameter is returned when the status is SUCCESS and is an OSS pre-signed URL.
	//
	// example:
	//
	// https://cas-documents-service.oss-cn-shanghai.aliyuncs.com/Batch_Upload_Monitor_Domain.xlsx?Expires=1753150095&OSSAccessKeyId=LTAIuSosQIEgsbko&Signature=d3pTFzTD07pXU11x7%2FekBbWqQfk%3D
	DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
	// The reason for the failure. This parameter is returned when the status is FAILED.
	//
	// example:
	//
	// NoPermission
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The expiration time of the download URL. The value is a UNIX timestamp in milliseconds. This parameter is returned when the status is SUCCESS.
	//
	// example:
	//
	// 1761448390
	ExpireTime *int64 `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The ID of the asynchronous export task.
	//
	// example:
	//
	// edd26f83-a5b0-4b7a-950b-ec4cd1b75397
	ExportTaskId *int64 `json:"ExportTaskId,omitempty" xml:"ExportTaskId,omitempty"`
	// The recommended file name.
	//
	// example:
	//
	// /crm-order-biz%3Bsrc%3Bmain%3Bresources%3Bmybatis%3Bmappers%3Brrscrm%3BOrderOutCountMapper.xml
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The status of the task. Valid values: INIT, RUNNING, SUCCESS, and FAILED.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The total number of exported records. This parameter is returned when the status is SUCCESS.
	//
	// example:
	//
	// 100
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s GetInventoryExportTaskStatusResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetInventoryExportTaskStatusResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetInventoryExportTaskStatusResponseBodyData) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *GetInventoryExportTaskStatusResponseBodyData) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetInventoryExportTaskStatusResponseBodyData) GetExpireTime() *int64 {
	return s.ExpireTime
}

func (s *GetInventoryExportTaskStatusResponseBodyData) GetExportTaskId() *int64 {
	return s.ExportTaskId
}

func (s *GetInventoryExportTaskStatusResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *GetInventoryExportTaskStatusResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetInventoryExportTaskStatusResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *GetInventoryExportTaskStatusResponseBodyData) SetDownloadUrl(v string) *GetInventoryExportTaskStatusResponseBodyData {
	s.DownloadUrl = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBodyData) SetErrorMessage(v string) *GetInventoryExportTaskStatusResponseBodyData {
	s.ErrorMessage = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBodyData) SetExpireTime(v int64) *GetInventoryExportTaskStatusResponseBodyData {
	s.ExpireTime = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBodyData) SetExportTaskId(v int64) *GetInventoryExportTaskStatusResponseBodyData {
	s.ExportTaskId = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBodyData) SetFileName(v string) *GetInventoryExportTaskStatusResponseBodyData {
	s.FileName = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBodyData) SetStatus(v string) *GetInventoryExportTaskStatusResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBodyData) SetTotalCount(v int32) *GetInventoryExportTaskStatusResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *GetInventoryExportTaskStatusResponseBodyData) Validate() error {
	return dara.Validate(s)
}
