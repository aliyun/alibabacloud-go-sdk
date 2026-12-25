// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportInventoryAssetResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetData(v *ExportInventoryAssetResponseBodyData) *ExportInventoryAssetResponseBody
  GetData() *ExportInventoryAssetResponseBodyData 
  SetErrorCode(v string) *ExportInventoryAssetResponseBody
  GetErrorCode() *string 
  SetErrorMessage(v string) *ExportInventoryAssetResponseBody
  GetErrorMessage() *string 
  SetRequestId(v string) *ExportInventoryAssetResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *ExportInventoryAssetResponseBody
  GetSuccess() *bool 
}

type ExportInventoryAssetResponseBody struct {
  // The paginated result of the inventory task list.
  Data *ExportInventoryAssetResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s ExportInventoryAssetResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExportInventoryAssetResponseBody) GoString() string {
  return s.String()
}

func (s *ExportInventoryAssetResponseBody) GetData() *ExportInventoryAssetResponseBodyData  {
  return s.Data
}

func (s *ExportInventoryAssetResponseBody) GetErrorCode() *string  {
  return s.ErrorCode
}

func (s *ExportInventoryAssetResponseBody) GetErrorMessage() *string  {
  return s.ErrorMessage
}

func (s *ExportInventoryAssetResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExportInventoryAssetResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *ExportInventoryAssetResponseBody) SetData(v *ExportInventoryAssetResponseBodyData) *ExportInventoryAssetResponseBody {
  s.Data = v
  return s
}

func (s *ExportInventoryAssetResponseBody) SetErrorCode(v string) *ExportInventoryAssetResponseBody {
  s.ErrorCode = &v
  return s
}

func (s *ExportInventoryAssetResponseBody) SetErrorMessage(v string) *ExportInventoryAssetResponseBody {
  s.ErrorMessage = &v
  return s
}

func (s *ExportInventoryAssetResponseBody) SetRequestId(v string) *ExportInventoryAssetResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExportInventoryAssetResponseBody) SetSuccess(v bool) *ExportInventoryAssetResponseBody {
  s.Success = &v
  return s
}

func (s *ExportInventoryAssetResponseBody) Validate() error {
  if s.Data != nil {
    if err := s.Data.Validate(); err != nil {
      return err
    }
  }
  return nil
}

type ExportInventoryAssetResponseBodyData struct {
  // The temporary download URL for the XLSX file, which is a pre-signed OSS URL.
  // 
  // example:
  // 
  // https://cas-documents-service.oss-cn-shanghai.aliyuncs.com/Batch_Upload_Monitor_Domain.xlsx?Expires=1756865597&OSSAccessKeyId=LTAIuSosQIEgsbko&Signature=PbiIBNqP9jIBScrwQQFbgFPwNF4%3D
  DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
  // The expiration time of the download URL, represented as a UNIX timestamp in milliseconds.
  // 
  // example:
  // 
  // 1766718830
  ExpireTime *int64 `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
  // The recommended file name for saving the exported file.
  // 
  // example:
  // 
  // insert.sql
  FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
  // The total number of exported records.
  // 
  // example:
  // 
  // 10
  TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ExportInventoryAssetResponseBodyData) String() string {
  return dara.Prettify(s)
}

func (s ExportInventoryAssetResponseBodyData) GoString() string {
  return s.String()
}

func (s *ExportInventoryAssetResponseBodyData) GetDownloadUrl() *string  {
  return s.DownloadUrl
}

func (s *ExportInventoryAssetResponseBodyData) GetExpireTime() *int64  {
  return s.ExpireTime
}

func (s *ExportInventoryAssetResponseBodyData) GetFileName() *string  {
  return s.FileName
}

func (s *ExportInventoryAssetResponseBodyData) GetTotalCount() *int32  {
  return s.TotalCount
}

func (s *ExportInventoryAssetResponseBodyData) SetDownloadUrl(v string) *ExportInventoryAssetResponseBodyData {
  s.DownloadUrl = &v
  return s
}

func (s *ExportInventoryAssetResponseBodyData) SetExpireTime(v int64) *ExportInventoryAssetResponseBodyData {
  s.ExpireTime = &v
  return s
}

func (s *ExportInventoryAssetResponseBodyData) SetFileName(v string) *ExportInventoryAssetResponseBodyData {
  s.FileName = &v
  return s
}

func (s *ExportInventoryAssetResponseBodyData) SetTotalCount(v int32) *ExportInventoryAssetResponseBodyData {
  s.TotalCount = &v
  return s
}

func (s *ExportInventoryAssetResponseBodyData) Validate() error {
  return dara.Validate(s)
}

