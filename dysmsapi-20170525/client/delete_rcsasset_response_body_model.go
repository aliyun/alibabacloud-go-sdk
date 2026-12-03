// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteRCSAssetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *DeleteRCSAssetResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *DeleteRCSAssetResponseBody
	GetCode() *string
	SetData(v bool) *DeleteRCSAssetResponseBody
	GetData() *bool
	SetMessage(v string) *DeleteRCSAssetResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteRCSAssetResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteRCSAssetResponseBody
	GetSuccess() *bool
}

type DeleteRCSAssetResponseBody struct {
	// The detailed information returned when access is denied.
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
	// The deletion result. Valid values:
	//
	// - **true**: The deletion succeeded.
	//
	// - **false**: The deletion failed.
	//
	// example:
	//
	// true
	Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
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
	// - **true**: The call succeeded.
	//
	// - **false**: The call failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteRCSAssetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteRCSAssetResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteRCSAssetResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *DeleteRCSAssetResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteRCSAssetResponseBody) GetData() *bool {
	return s.Data
}

func (s *DeleteRCSAssetResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteRCSAssetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteRCSAssetResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteRCSAssetResponseBody) SetAccessDeniedDetail(v string) *DeleteRCSAssetResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *DeleteRCSAssetResponseBody) SetCode(v string) *DeleteRCSAssetResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteRCSAssetResponseBody) SetData(v bool) *DeleteRCSAssetResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteRCSAssetResponseBody) SetMessage(v string) *DeleteRCSAssetResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteRCSAssetResponseBody) SetRequestId(v string) *DeleteRCSAssetResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteRCSAssetResponseBody) SetSuccess(v bool) *DeleteRCSAssetResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteRCSAssetResponseBody) Validate() error {
	return dara.Validate(s)
}
