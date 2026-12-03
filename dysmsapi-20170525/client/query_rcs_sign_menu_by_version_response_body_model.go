// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRcsSignMenuByVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryRcsSignMenuByVersionResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *QueryRcsSignMenuByVersionResponseBody
	GetCode() *string
	SetData(v map[string]interface{}) *QueryRcsSignMenuByVersionResponseBody
	GetData() map[string]interface{}
	SetMessage(v string) *QueryRcsSignMenuByVersionResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryRcsSignMenuByVersionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryRcsSignMenuByVersionResponseBody
	GetSuccess() *bool
}

type QueryRcsSignMenuByVersionResponseBody struct {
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
	// The response data, which includes `MenuContent` (the menu content in JSON format).
	//
	// example:
	//
	// {
	//
	//     "MenuContent": "{\n  \"menu\": {\n    \"entries\": [\n      {\n        \"reply\": {\n          \"displayText\": \"Business consultation\",\n          \"postback\": { \"data\": \"e1f2a3b4-c5d6-7890-ef12-345678901234\" }\n        }\n      },\n      {\n        \"menu\": {\n          \"displayText\": \"More services\",\n          \"entries\": [\n            {\n              \"reply\": {\n                \"displayText\": \"Plan query\",\n                \"postback\": { \"data\": \"f2a3b4c5-d6e7-8901-f234-567890123456\" }\n              }\n            }\n          ]\n        }\n      }\n    ]\n  }\n}"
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
	// Specifies whether the call is successful. Valid values:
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

func (s QueryRcsSignMenuByVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryRcsSignMenuByVersionResponseBody) GoString() string {
	return s.String()
}

func (s *QueryRcsSignMenuByVersionResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryRcsSignMenuByVersionResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryRcsSignMenuByVersionResponseBody) GetData() map[string]interface{} {
	return s.Data
}

func (s *QueryRcsSignMenuByVersionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryRcsSignMenuByVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryRcsSignMenuByVersionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryRcsSignMenuByVersionResponseBody) SetAccessDeniedDetail(v string) *QueryRcsSignMenuByVersionResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryRcsSignMenuByVersionResponseBody) SetCode(v string) *QueryRcsSignMenuByVersionResponseBody {
	s.Code = &v
	return s
}

func (s *QueryRcsSignMenuByVersionResponseBody) SetData(v map[string]interface{}) *QueryRcsSignMenuByVersionResponseBody {
	s.Data = v
	return s
}

func (s *QueryRcsSignMenuByVersionResponseBody) SetMessage(v string) *QueryRcsSignMenuByVersionResponseBody {
	s.Message = &v
	return s
}

func (s *QueryRcsSignMenuByVersionResponseBody) SetRequestId(v string) *QueryRcsSignMenuByVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryRcsSignMenuByVersionResponseBody) SetSuccess(v bool) *QueryRcsSignMenuByVersionResponseBody {
	s.Success = &v
	return s
}

func (s *QueryRcsSignMenuByVersionResponseBody) Validate() error {
	return dara.Validate(s)
}
