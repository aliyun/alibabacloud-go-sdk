// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetForecastAgentInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *SetForecastAgentInstanceResponseBody
	GetErrorCode() *string
	SetHttpStatusCode(v int32) *SetForecastAgentInstanceResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *SetForecastAgentInstanceResponseBody
	GetMessage() *string
	SetRequestId(v string) *SetForecastAgentInstanceResponseBody
	GetRequestId() *string
	SetRoot(v *SetForecastAgentInstanceResponseBodyRoot) *SetForecastAgentInstanceResponseBody
	GetRoot() *SetForecastAgentInstanceResponseBodyRoot
	SetSuccess(v bool) *SetForecastAgentInstanceResponseBody
	GetSuccess() *bool
}

type SetForecastAgentInstanceResponseBody struct {
	// The error code.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the operation fails.
	//
	// example:
	//
	// UnknownError
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 7FAD400F-7A5C-4193-8F9A-39D86C4F0231
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The information related to Dify.
	Root *SetForecastAgentInstanceResponseBodyRoot `json:"Root,omitempty" xml:"Root,omitempty" type:"Struct"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SetForecastAgentInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetForecastAgentInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *SetForecastAgentInstanceResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *SetForecastAgentInstanceResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *SetForecastAgentInstanceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SetForecastAgentInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetForecastAgentInstanceResponseBody) GetRoot() *SetForecastAgentInstanceResponseBodyRoot {
	return s.Root
}

func (s *SetForecastAgentInstanceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SetForecastAgentInstanceResponseBody) SetErrorCode(v string) *SetForecastAgentInstanceResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *SetForecastAgentInstanceResponseBody) SetHttpStatusCode(v int32) *SetForecastAgentInstanceResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *SetForecastAgentInstanceResponseBody) SetMessage(v string) *SetForecastAgentInstanceResponseBody {
	s.Message = &v
	return s
}

func (s *SetForecastAgentInstanceResponseBody) SetRequestId(v string) *SetForecastAgentInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetForecastAgentInstanceResponseBody) SetRoot(v *SetForecastAgentInstanceResponseBodyRoot) *SetForecastAgentInstanceResponseBody {
	s.Root = v
	return s
}

func (s *SetForecastAgentInstanceResponseBody) SetSuccess(v bool) *SetForecastAgentInstanceResponseBody {
	s.Success = &v
	return s
}

func (s *SetForecastAgentInstanceResponseBody) Validate() error {
	if s.Root != nil {
		if err := s.Root.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SetForecastAgentInstanceResponseBodyRoot struct {
	// The identity identifier of the instance.
	//
	// example:
	//
	// dcf4bf7c47f011ef800000163e1474a0
	ForecastAgentIdentity *string `json:"ForecastAgentIdentity,omitempty" xml:"ForecastAgentIdentity,omitempty"`
	// The instance identity.
	//
	// example:
	//
	// dcf4bf7c47f011ef800000163e1474a0
	InstanceUuid *string `json:"InstanceUuid,omitempty" xml:"InstanceUuid,omitempty"`
}

func (s SetForecastAgentInstanceResponseBodyRoot) String() string {
	return dara.Prettify(s)
}

func (s SetForecastAgentInstanceResponseBodyRoot) GoString() string {
	return s.String()
}

func (s *SetForecastAgentInstanceResponseBodyRoot) GetForecastAgentIdentity() *string {
	return s.ForecastAgentIdentity
}

func (s *SetForecastAgentInstanceResponseBodyRoot) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *SetForecastAgentInstanceResponseBodyRoot) SetForecastAgentIdentity(v string) *SetForecastAgentInstanceResponseBodyRoot {
	s.ForecastAgentIdentity = &v
	return s
}

func (s *SetForecastAgentInstanceResponseBodyRoot) SetInstanceUuid(v string) *SetForecastAgentInstanceResponseBodyRoot {
	s.InstanceUuid = &v
	return s
}

func (s *SetForecastAgentInstanceResponseBodyRoot) Validate() error {
	return dara.Validate(s)
}
