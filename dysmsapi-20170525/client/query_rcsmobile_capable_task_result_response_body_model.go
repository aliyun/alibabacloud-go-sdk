// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSMobileCapableTaskResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryRCSMobileCapableTaskResultResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *QueryRCSMobileCapableTaskResultResponseBody
	GetCode() *string
	SetData(v map[string]interface{}) *QueryRCSMobileCapableTaskResultResponseBody
	GetData() map[string]interface{}
	SetMessage(v string) *QueryRCSMobileCapableTaskResultResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryRCSMobileCapableTaskResultResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryRCSMobileCapableTaskResultResponseBody
	GetSuccess() *bool
}

type QueryRCSMobileCapableTaskResultResponseBody struct {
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
	// The returned data. For more information, see the Data response structure description below.
	//
	// example:
	//
	// {
	//
	//   "Finished": true,
	//
	//   "Supported": "MTg4Njg**************jgxMDAwMDM=",
	//
	//   "NotSupported": "",
	//
	//   "Unknown": "",
	//
	//   "Invalid": ""
	//
	// }
	Data map[string]interface{} `json:"Data,omitempty" xml:"Data,omitempty"`
	// The description of the status code.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A90E4451-FED7-49D2-87C8-00700A8C4D0D
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryRCSMobileCapableTaskResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSMobileCapableTaskResultResponseBody) GoString() string {
	return s.String()
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) GetData() map[string]interface{} {
	return s.Data
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) SetAccessDeniedDetail(v string) *QueryRCSMobileCapableTaskResultResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) SetCode(v string) *QueryRCSMobileCapableTaskResultResponseBody {
	s.Code = &v
	return s
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) SetData(v map[string]interface{}) *QueryRCSMobileCapableTaskResultResponseBody {
	s.Data = v
	return s
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) SetMessage(v string) *QueryRCSMobileCapableTaskResultResponseBody {
	s.Message = &v
	return s
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) SetRequestId(v string) *QueryRCSMobileCapableTaskResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) SetSuccess(v bool) *QueryRCSMobileCapableTaskResultResponseBody {
	s.Success = &v
	return s
}

func (s *QueryRCSMobileCapableTaskResultResponseBody) Validate() error {
	return dara.Validate(s)
}
