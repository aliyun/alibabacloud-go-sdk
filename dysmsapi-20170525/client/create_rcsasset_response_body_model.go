// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRCSAssetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *CreateRCSAssetResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *CreateRCSAssetResponseBody
	GetCode() *string
	SetData(v map[string]interface{}) *CreateRCSAssetResponseBody
	GetData() map[string]interface{}
	SetMessage(v string) *CreateRCSAssetResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateRCSAssetResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateRCSAssetResponseBody
	GetSuccess() *bool
}

type CreateRCSAssetResponseBody struct {
	// The details returned when access is denied.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code of the request. A value of OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	//
	// example:
	//
	// {
	//
	//     "assetCode": "ASSET_1721932656000a1b2c3"
	//
	//   }
	Data map[string]interface{} `json:"Data,omitempty" xml:"Data,omitempty"`
	// The description of the status code.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// A90E4451-FED7-49D2-87C8-00700A8C4D0D
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. Valid values:
	//
	// - **true**: The call is successful.
	//
	// - **false**: The call fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateRCSAssetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateRCSAssetResponseBody) GoString() string {
	return s.String()
}

func (s *CreateRCSAssetResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *CreateRCSAssetResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateRCSAssetResponseBody) GetData() map[string]interface{} {
	return s.Data
}

func (s *CreateRCSAssetResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateRCSAssetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateRCSAssetResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateRCSAssetResponseBody) SetAccessDeniedDetail(v string) *CreateRCSAssetResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *CreateRCSAssetResponseBody) SetCode(v string) *CreateRCSAssetResponseBody {
	s.Code = &v
	return s
}

func (s *CreateRCSAssetResponseBody) SetData(v map[string]interface{}) *CreateRCSAssetResponseBody {
	s.Data = v
	return s
}

func (s *CreateRCSAssetResponseBody) SetMessage(v string) *CreateRCSAssetResponseBody {
	s.Message = &v
	return s
}

func (s *CreateRCSAssetResponseBody) SetRequestId(v string) *CreateRCSAssetResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateRCSAssetResponseBody) SetSuccess(v bool) *CreateRCSAssetResponseBody {
	s.Success = &v
	return s
}

func (s *CreateRCSAssetResponseBody) Validate() error {
	return dara.Validate(s)
}
