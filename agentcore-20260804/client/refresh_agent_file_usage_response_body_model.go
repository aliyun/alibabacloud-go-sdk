// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshAgentFileUsageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *RefreshAgentFileUsageResponseBody
	GetCode() *string
	SetData(v *RefreshAgentFileUsageResponseBodyData) *RefreshAgentFileUsageResponseBody
	GetData() *RefreshAgentFileUsageResponseBodyData
	SetHttpStatusCode(v int32) *RefreshAgentFileUsageResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *RefreshAgentFileUsageResponseBody
	GetMessage() *string
	SetRequestId(v string) *RefreshAgentFileUsageResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *RefreshAgentFileUsageResponseBody
	GetSuccess() *bool
}

type RefreshAgentFileUsageResponseBody struct {
	// The business result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result of refreshing the file space usage of the agent.
	Data *RefreshAgentFileUsageResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned by the operation.
	//
	// example:
	//
	// 202
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the call result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request, which can be used to locate the call record.
	//
	// example:
	//
	// req-example
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the call was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s RefreshAgentFileUsageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RefreshAgentFileUsageResponseBody) GoString() string {
	return s.String()
}

func (s *RefreshAgentFileUsageResponseBody) GetCode() *string {
	return s.Code
}

func (s *RefreshAgentFileUsageResponseBody) GetData() *RefreshAgentFileUsageResponseBodyData {
	return s.Data
}

func (s *RefreshAgentFileUsageResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *RefreshAgentFileUsageResponseBody) GetMessage() *string {
	return s.Message
}

func (s *RefreshAgentFileUsageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RefreshAgentFileUsageResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *RefreshAgentFileUsageResponseBody) SetCode(v string) *RefreshAgentFileUsageResponseBody {
	s.Code = &v
	return s
}

func (s *RefreshAgentFileUsageResponseBody) SetData(v *RefreshAgentFileUsageResponseBodyData) *RefreshAgentFileUsageResponseBody {
	s.Data = v
	return s
}

func (s *RefreshAgentFileUsageResponseBody) SetHttpStatusCode(v int32) *RefreshAgentFileUsageResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *RefreshAgentFileUsageResponseBody) SetMessage(v string) *RefreshAgentFileUsageResponseBody {
	s.Message = &v
	return s
}

func (s *RefreshAgentFileUsageResponseBody) SetRequestId(v string) *RefreshAgentFileUsageResponseBody {
	s.RequestId = &v
	return s
}

func (s *RefreshAgentFileUsageResponseBody) SetSuccess(v bool) *RefreshAgentFileUsageResponseBody {
	s.Success = &v
	return s
}

func (s *RefreshAgentFileUsageResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type RefreshAgentFileUsageResponseBodyData struct {
	// The identifier of the capacity refresh, which can be used to match the refresh in subsequent usage queries.
	//
	// example:
	//
	// r1
	RefreshId *string `json:"refreshId,omitempty" xml:"refreshId,omitempty"`
}

func (s RefreshAgentFileUsageResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s RefreshAgentFileUsageResponseBodyData) GoString() string {
	return s.String()
}

func (s *RefreshAgentFileUsageResponseBodyData) GetRefreshId() *string {
	return s.RefreshId
}

func (s *RefreshAgentFileUsageResponseBodyData) SetRefreshId(v string) *RefreshAgentFileUsageResponseBodyData {
	s.RefreshId = &v
	return s
}

func (s *RefreshAgentFileUsageResponseBodyData) Validate() error {
	return dara.Validate(s)
}
