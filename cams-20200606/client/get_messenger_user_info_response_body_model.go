// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMessengerUserInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetMessengerUserInfoResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *GetMessengerUserInfoResponseBody
	GetCode() *string
	SetData(v *GetMessengerUserInfoResponseBodyData) *GetMessengerUserInfoResponseBody
	GetData() *GetMessengerUserInfoResponseBodyData
	SetMessage(v string) *GetMessengerUserInfoResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetMessengerUserInfoResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetMessengerUserInfoResponseBody
	GetSuccess() *bool
}

type GetMessengerUserInfoResponseBody struct {
	// The access denial details.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The request status code. Valid values:
	//
	// - OK: The request is successful.
	//
	// - Other error codes. For more information, see [Error codes](https://help.aliyun.com/document_detail/196974.html).
	//
	// example:
	//
	// Sample value
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	//
	// example:
	//
	// {"Name": "Test"}
	Data *GetMessengerUserInfoResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The returned message.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A8831569-3D0E-5168-8E19-462ACF9DD568
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the operation is successful. Valid values:
	//
	// - true: Successful.
	//
	// - false: Failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetMessengerUserInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMessengerUserInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetMessengerUserInfoResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetMessengerUserInfoResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetMessengerUserInfoResponseBody) GetData() *GetMessengerUserInfoResponseBodyData {
	return s.Data
}

func (s *GetMessengerUserInfoResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetMessengerUserInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMessengerUserInfoResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetMessengerUserInfoResponseBody) SetAccessDeniedDetail(v string) *GetMessengerUserInfoResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetMessengerUserInfoResponseBody) SetCode(v string) *GetMessengerUserInfoResponseBody {
	s.Code = &v
	return s
}

func (s *GetMessengerUserInfoResponseBody) SetData(v *GetMessengerUserInfoResponseBodyData) *GetMessengerUserInfoResponseBody {
	s.Data = v
	return s
}

func (s *GetMessengerUserInfoResponseBody) SetMessage(v string) *GetMessengerUserInfoResponseBody {
	s.Message = &v
	return s
}

func (s *GetMessengerUserInfoResponseBody) SetRequestId(v string) *GetMessengerUserInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMessengerUserInfoResponseBody) SetSuccess(v bool) *GetMessengerUserInfoResponseBody {
	s.Success = &v
	return s
}

func (s *GetMessengerUserInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMessengerUserInfoResponseBodyData struct {
	// The personnel ID.
	//
	// example:
	//
	// Sample value
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name.
	//
	// example:
	//
	// Sample value
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The image URL.
	//
	// example:
	//
	// {"data":{"is_silhouette":false,"width":50,"url":"https://platform-lookaside.fbsbx.com/platform/profilepic/?eai=Aa4GrcPn_GreVmnksES-ikHy_fWLYbwACaaEnVMxMwYV0XtSBJqPtoqBUH4Z6RNXYEWVqqyuQ6_T&psid=25422133907435439&height=50&width=50&ext=1797389880&hash=Afugk9UPjVZkA-OkTjSoDlf-","height":50}}
	Picture map[string]interface{} `json:"Picture,omitempty" xml:"Picture,omitempty"`
}

func (s GetMessengerUserInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMessengerUserInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMessengerUserInfoResponseBodyData) GetId() *string {
	return s.Id
}

func (s *GetMessengerUserInfoResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetMessengerUserInfoResponseBodyData) GetPicture() map[string]interface{} {
	return s.Picture
}

func (s *GetMessengerUserInfoResponseBodyData) SetId(v string) *GetMessengerUserInfoResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetMessengerUserInfoResponseBodyData) SetName(v string) *GetMessengerUserInfoResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetMessengerUserInfoResponseBodyData) SetPicture(v map[string]interface{}) *GetMessengerUserInfoResponseBodyData {
	s.Picture = v
	return s
}

func (s *GetMessengerUserInfoResponseBodyData) Validate() error {
	return dara.Validate(s)
}
