// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchBatchTaskTypeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SwitchBatchTaskTypeResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *SwitchBatchTaskTypeResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *SwitchBatchTaskTypeResponseBody
	GetMessage() *string
	SetRequestId(v string) *SwitchBatchTaskTypeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SwitchBatchTaskTypeResponseBody
	GetSuccess() *bool
}

type SwitchBatchTaskTypeResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error details of the backend response.
	//
	// example:
	//
	// internal error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SwitchBatchTaskTypeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SwitchBatchTaskTypeResponseBody) GoString() string {
	return s.String()
}

func (s *SwitchBatchTaskTypeResponseBody) GetCode() *string {
	return s.Code
}

func (s *SwitchBatchTaskTypeResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *SwitchBatchTaskTypeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SwitchBatchTaskTypeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SwitchBatchTaskTypeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SwitchBatchTaskTypeResponseBody) SetCode(v string) *SwitchBatchTaskTypeResponseBody {
	s.Code = &v
	return s
}

func (s *SwitchBatchTaskTypeResponseBody) SetHttpStatusCode(v int32) *SwitchBatchTaskTypeResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *SwitchBatchTaskTypeResponseBody) SetMessage(v string) *SwitchBatchTaskTypeResponseBody {
	s.Message = &v
	return s
}

func (s *SwitchBatchTaskTypeResponseBody) SetRequestId(v string) *SwitchBatchTaskTypeResponseBody {
	s.RequestId = &v
	return s
}

func (s *SwitchBatchTaskTypeResponseBody) SetSuccess(v bool) *SwitchBatchTaskTypeResponseBody {
	s.Success = &v
	return s
}

func (s *SwitchBatchTaskTypeResponseBody) Validate() error {
	return dara.Validate(s)
}
