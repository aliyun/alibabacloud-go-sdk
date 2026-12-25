// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportInventoryKnowledgeResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetData(v *ExportInventoryKnowledgeResponseBodyData) *ExportInventoryKnowledgeResponseBody
  GetData() *ExportInventoryKnowledgeResponseBodyData 
  SetErrorCode(v string) *ExportInventoryKnowledgeResponseBody
  GetErrorCode() *string 
  SetErrorMessage(v string) *ExportInventoryKnowledgeResponseBody
  GetErrorMessage() *string 
  SetRequestId(v string) *ExportInventoryKnowledgeResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *ExportInventoryKnowledgeResponseBody
  GetSuccess() *bool 
}

type ExportInventoryKnowledgeResponseBody struct {
  // The data information returned in the response.
  Data *ExportInventoryKnowledgeResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s ExportInventoryKnowledgeResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExportInventoryKnowledgeResponseBody) GoString() string {
  return s.String()
}

func (s *ExportInventoryKnowledgeResponseBody) GetData() *ExportInventoryKnowledgeResponseBodyData  {
  return s.Data
}

func (s *ExportInventoryKnowledgeResponseBody) GetErrorCode() *string  {
  return s.ErrorCode
}

func (s *ExportInventoryKnowledgeResponseBody) GetErrorMessage() *string  {
  return s.ErrorMessage
}

func (s *ExportInventoryKnowledgeResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExportInventoryKnowledgeResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *ExportInventoryKnowledgeResponseBody) SetData(v *ExportInventoryKnowledgeResponseBodyData) *ExportInventoryKnowledgeResponseBody {
  s.Data = v
  return s
}

func (s *ExportInventoryKnowledgeResponseBody) SetErrorCode(v string) *ExportInventoryKnowledgeResponseBody {
  s.ErrorCode = &v
  return s
}

func (s *ExportInventoryKnowledgeResponseBody) SetErrorMessage(v string) *ExportInventoryKnowledgeResponseBody {
  s.ErrorMessage = &v
  return s
}

func (s *ExportInventoryKnowledgeResponseBody) SetRequestId(v string) *ExportInventoryKnowledgeResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExportInventoryKnowledgeResponseBody) SetSuccess(v bool) *ExportInventoryKnowledgeResponseBody {
  s.Success = &v
  return s
}

func (s *ExportInventoryKnowledgeResponseBody) Validate() error {
  if s.Data != nil {
    if err := s.Data.Validate(); err != nil {
      return err
    }
  }
  return nil
}

type ExportInventoryKnowledgeResponseBodyData struct {
  // The temporary download URL for the XLSX file, which is an OSS pre-signed URL.
  // 
  // example:
  // 
  // https://cas-documents-service.oss-cn-shanghai.aliyuncs.com/Batch_Upload_Monitor_Domain.xlsx?Expires=1753150095&OSSAccessKeyId=LTAIuSosQIEgsbko&Signature=d3pTFzTD07pXU11x7%2FekBbWqQfk%3D
  DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
  // The expiration time of the download URL, represented as a UNIX timestamp in milliseconds.
  // 
  // example:
  // 
  // 1761448390
  ExpireTime *int64 `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
  // The recommended file name for saving the file.
  // 
  // example:
  // 
  // /crm-order-biz%3Bsrc%3Bmain%3Bresources%3Bmybatis%3Bmappers%3Brrscrm%3BOrderOutCountMapper.xml
  FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
  // The total number of exported records.
  // 
  // example:
  // 
  // 10
  TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ExportInventoryKnowledgeResponseBodyData) String() string {
  return dara.Prettify(s)
}

func (s ExportInventoryKnowledgeResponseBodyData) GoString() string {
  return s.String()
}

func (s *ExportInventoryKnowledgeResponseBodyData) GetDownloadUrl() *string  {
  return s.DownloadUrl
}

func (s *ExportInventoryKnowledgeResponseBodyData) GetExpireTime() *int64  {
  return s.ExpireTime
}

func (s *ExportInventoryKnowledgeResponseBodyData) GetFileName() *string  {
  return s.FileName
}

func (s *ExportInventoryKnowledgeResponseBodyData) GetTotalCount() *int32  {
  return s.TotalCount
}

func (s *ExportInventoryKnowledgeResponseBodyData) SetDownloadUrl(v string) *ExportInventoryKnowledgeResponseBodyData {
  s.DownloadUrl = &v
  return s
}

func (s *ExportInventoryKnowledgeResponseBodyData) SetExpireTime(v int64) *ExportInventoryKnowledgeResponseBodyData {
  s.ExpireTime = &v
  return s
}

func (s *ExportInventoryKnowledgeResponseBodyData) SetFileName(v string) *ExportInventoryKnowledgeResponseBodyData {
  s.FileName = &v
  return s
}

func (s *ExportInventoryKnowledgeResponseBodyData) SetTotalCount(v int32) *ExportInventoryKnowledgeResponseBodyData {
  s.TotalCount = &v
  return s
}

func (s *ExportInventoryKnowledgeResponseBodyData) Validate() error {
  return dara.Validate(s)
}

