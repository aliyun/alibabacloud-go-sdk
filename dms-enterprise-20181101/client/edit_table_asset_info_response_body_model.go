// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEditTableAssetInfoResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetData(v bool) *EditTableAssetInfoResponseBody
  GetData() *bool 
  SetErrorCode(v string) *EditTableAssetInfoResponseBody
  GetErrorCode() *string 
  SetErrorMessage(v string) *EditTableAssetInfoResponseBody
  GetErrorMessage() *string 
  SetRequestId(v string) *EditTableAssetInfoResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *EditTableAssetInfoResponseBody
  GetSuccess() *bool 
}

type EditTableAssetInfoResponseBody struct {
  // The paginated results of table assets.
  // 
  // example:
  // 
  // true
  Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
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

func (s EditTableAssetInfoResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EditTableAssetInfoResponseBody) GoString() string {
  return s.String()
}

func (s *EditTableAssetInfoResponseBody) GetData() *bool  {
  return s.Data
}

func (s *EditTableAssetInfoResponseBody) GetErrorCode() *string  {
  return s.ErrorCode
}

func (s *EditTableAssetInfoResponseBody) GetErrorMessage() *string  {
  return s.ErrorMessage
}

func (s *EditTableAssetInfoResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EditTableAssetInfoResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *EditTableAssetInfoResponseBody) SetData(v bool) *EditTableAssetInfoResponseBody {
  s.Data = &v
  return s
}

func (s *EditTableAssetInfoResponseBody) SetErrorCode(v string) *EditTableAssetInfoResponseBody {
  s.ErrorCode = &v
  return s
}

func (s *EditTableAssetInfoResponseBody) SetErrorMessage(v string) *EditTableAssetInfoResponseBody {
  s.ErrorMessage = &v
  return s
}

func (s *EditTableAssetInfoResponseBody) SetRequestId(v string) *EditTableAssetInfoResponseBody {
  s.RequestId = &v
  return s
}

func (s *EditTableAssetInfoResponseBody) SetSuccess(v bool) *EditTableAssetInfoResponseBody {
  s.Success = &v
  return s
}

func (s *EditTableAssetInfoResponseBody) Validate() error {
  return dara.Validate(s)
}

