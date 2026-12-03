// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstagramUserInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetInstagramUserInfoResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *GetInstagramUserInfoResponseBody
	GetCode() *string
	SetData(v *GetInstagramUserInfoResponseBodyData) *GetInstagramUserInfoResponseBody
	GetData() *GetInstagramUserInfoResponseBodyData
	SetMessage(v string) *GetInstagramUserInfoResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetInstagramUserInfoResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetInstagramUserInfoResponseBody
	GetSuccess() *bool
}

type GetInstagramUserInfoResponseBody struct {
	// The access denial details.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The request status code.
	//
	// - A return value of OK indicates that the request is successful.
	//
	// - For other error codes, see [Error codes](https://help.aliyun.com/document_detail/196974.html).
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data object.
	//
	// example:
	//
	// {"Name": "Test"}
	Data *GetInstagramUserInfoResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message.
	//
	// example:
	//
	// Example value example value example value
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// DED***
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. Valid values:
	//
	// - **true**: The call is successful.
	//
	// - **false**: The call failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetInstagramUserInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetInstagramUserInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetInstagramUserInfoResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetInstagramUserInfoResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetInstagramUserInfoResponseBody) GetData() *GetInstagramUserInfoResponseBodyData {
	return s.Data
}

func (s *GetInstagramUserInfoResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetInstagramUserInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetInstagramUserInfoResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetInstagramUserInfoResponseBody) SetAccessDeniedDetail(v string) *GetInstagramUserInfoResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetInstagramUserInfoResponseBody) SetCode(v string) *GetInstagramUserInfoResponseBody {
	s.Code = &v
	return s
}

func (s *GetInstagramUserInfoResponseBody) SetData(v *GetInstagramUserInfoResponseBodyData) *GetInstagramUserInfoResponseBody {
	s.Data = v
	return s
}

func (s *GetInstagramUserInfoResponseBody) SetMessage(v string) *GetInstagramUserInfoResponseBody {
	s.Message = &v
	return s
}

func (s *GetInstagramUserInfoResponseBody) SetRequestId(v string) *GetInstagramUserInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetInstagramUserInfoResponseBody) SetSuccess(v bool) *GetInstagramUserInfoResponseBody {
	s.Success = &v
	return s
}

func (s *GetInstagramUserInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetInstagramUserInfoResponseBodyData struct {
	// The ID.
	//
	// example:
	//
	// 399393****
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The template name.
	//
	// example:
	//
	// Name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The username.
	//
	// example:
	//
	// Name-Test
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s GetInstagramUserInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetInstagramUserInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetInstagramUserInfoResponseBodyData) GetId() *string {
	return s.Id
}

func (s *GetInstagramUserInfoResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetInstagramUserInfoResponseBodyData) GetUsername() *string {
	return s.Username
}

func (s *GetInstagramUserInfoResponseBodyData) SetId(v string) *GetInstagramUserInfoResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetInstagramUserInfoResponseBodyData) SetName(v string) *GetInstagramUserInfoResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetInstagramUserInfoResponseBodyData) SetUsername(v string) *GetInstagramUserInfoResponseBodyData {
	s.Username = &v
	return s
}

func (s *GetInstagramUserInfoResponseBodyData) Validate() error {
	return dara.Validate(s)
}
