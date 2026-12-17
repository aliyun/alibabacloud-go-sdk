// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetServiceDictionaryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v map[string]interface{}) *GetServiceDictionaryResponseBody
	GetData() map[string]interface{}
	SetRequestId(v string) *GetServiceDictionaryResponseBody
	GetRequestId() *string
}

type GetServiceDictionaryResponseBody struct {
	// The dictionary query result. The outer key is the application ID (PID), the inner key is the dictionary code, and the inner value is the text corresponding to the code.
	//
	// example:
	//
	// {"app1":{"exc1":"NullPointerException"}}
	Data map[string]interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The ID of the request. You can use the request ID to locate and troubleshoot issues.
	//
	// example:
	//
	// 7c23e9a4-cd4b-4d9d-8fef-83d628fdc5a1
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetServiceDictionaryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetServiceDictionaryResponseBody) GoString() string {
	return s.String()
}

func (s *GetServiceDictionaryResponseBody) GetData() map[string]interface{} {
	return s.Data
}

func (s *GetServiceDictionaryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetServiceDictionaryResponseBody) SetData(v map[string]interface{}) *GetServiceDictionaryResponseBody {
	s.Data = v
	return s
}

func (s *GetServiceDictionaryResponseBody) SetRequestId(v string) *GetServiceDictionaryResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetServiceDictionaryResponseBody) Validate() error {
	return dara.Validate(s)
}
