// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTelemetryStoreInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetTelemetryStoreInstanceResponseBody
	GetCode() *string
	SetData(v *GetTelemetryStoreInstanceResponseBodyData) *GetTelemetryStoreInstanceResponseBody
	GetData() *GetTelemetryStoreInstanceResponseBodyData
	SetErrorMessage(v string) *GetTelemetryStoreInstanceResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *GetTelemetryStoreInstanceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetTelemetryStoreInstanceResponseBody
	GetSuccess() *bool
}

type GetTelemetryStoreInstanceResponseBody struct {
	// The business error code. This parameter is usually empty or not returned when the request is successful.
	//
	// example:
	//
	// Telemetry.InvalidParams
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The underlying Simple Log Service and observability storage instance status.
	Data *GetTelemetryStoreInstanceResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The business error message. This parameter is usually empty or not returned when the request is successful. The language of the message is determined by the `locale` parameter.
	//
	// example:
	//
	// Invalid request parameters
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The request ID, which is used to locate and troubleshoot issues.
	//
	// example:
	//
	// 01A1F397-6D12-12CF-9575-FF4383C5EA11
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request was processed successfully. Valid values: `true` for success and `false` for failure.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetTelemetryStoreInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTelemetryStoreInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *GetTelemetryStoreInstanceResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetTelemetryStoreInstanceResponseBody) GetData() *GetTelemetryStoreInstanceResponseBodyData {
	return s.Data
}

func (s *GetTelemetryStoreInstanceResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetTelemetryStoreInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTelemetryStoreInstanceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetTelemetryStoreInstanceResponseBody) SetCode(v string) *GetTelemetryStoreInstanceResponseBody {
	s.Code = &v
	return s
}

func (s *GetTelemetryStoreInstanceResponseBody) SetData(v *GetTelemetryStoreInstanceResponseBodyData) *GetTelemetryStoreInstanceResponseBody {
	s.Data = v
	return s
}

func (s *GetTelemetryStoreInstanceResponseBody) SetErrorMessage(v string) *GetTelemetryStoreInstanceResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetTelemetryStoreInstanceResponseBody) SetRequestId(v string) *GetTelemetryStoreInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTelemetryStoreInstanceResponseBody) SetSuccess(v bool) *GetTelemetryStoreInstanceResponseBody {
	s.Success = &v
	return s
}

func (s *GetTelemetryStoreInstanceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTelemetryStoreInstanceResponseBodyData struct {
	// The storage instance information. This parameter may be empty if the instance is not ready.
	InstanceInfo *GetTelemetryStoreInstanceResponseBodyDataInstanceInfo `json:"instanceInfo,omitempty" xml:"instanceInfo,omitempty" type:"Struct"`
	// The storage instance status. Valid values: `NotExist` (no instance found), `NotReady` (the instance is in initialization or is temporarily unavailable for queries), and `Ready` (the instance is ready). This parameter may be empty if the underlying service is not activated.
	//
	// example:
	//
	// Ready
	InstanceStatus *string `json:"instanceStatus,omitempty" xml:"instanceStatus,omitempty"`
	// Indicates whether Simple Log Service is activated. If the value is `false`, activate Simple Log Service first. This status does not indicate whether the log delivery switch for the workspace is enabled.
	//
	// example:
	//
	// true
	ServiceOpenStatus *bool `json:"serviceOpenStatus,omitempty" xml:"serviceOpenStatus,omitempty"`
}

func (s GetTelemetryStoreInstanceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetTelemetryStoreInstanceResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetTelemetryStoreInstanceResponseBodyData) GetInstanceInfo() *GetTelemetryStoreInstanceResponseBodyDataInstanceInfo {
	return s.InstanceInfo
}

func (s *GetTelemetryStoreInstanceResponseBodyData) GetInstanceStatus() *string {
	return s.InstanceStatus
}

func (s *GetTelemetryStoreInstanceResponseBodyData) GetServiceOpenStatus() *bool {
	return s.ServiceOpenStatus
}

func (s *GetTelemetryStoreInstanceResponseBodyData) SetInstanceInfo(v *GetTelemetryStoreInstanceResponseBodyDataInstanceInfo) *GetTelemetryStoreInstanceResponseBodyData {
	s.InstanceInfo = v
	return s
}

func (s *GetTelemetryStoreInstanceResponseBodyData) SetInstanceStatus(v string) *GetTelemetryStoreInstanceResponseBodyData {
	s.InstanceStatus = &v
	return s
}

func (s *GetTelemetryStoreInstanceResponseBodyData) SetServiceOpenStatus(v bool) *GetTelemetryStoreInstanceResponseBodyData {
	s.ServiceOpenStatus = &v
	return s
}

func (s *GetTelemetryStoreInstanceResponseBodyData) Validate() error {
	if s.InstanceInfo != nil {
		if err := s.InstanceInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTelemetryStoreInstanceResponseBodyDataInstanceInfo struct {
	// The storage instance ID. In Simple Log Service scenarios, the format is `project/logstore`.
	//
	// example:
	//
	// example-project/bailian-model-audit-log
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
}

func (s GetTelemetryStoreInstanceResponseBodyDataInstanceInfo) String() string {
	return dara.Prettify(s)
}

func (s GetTelemetryStoreInstanceResponseBodyDataInstanceInfo) GoString() string {
	return s.String()
}

func (s *GetTelemetryStoreInstanceResponseBodyDataInstanceInfo) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetTelemetryStoreInstanceResponseBodyDataInstanceInfo) SetInstanceId(v string) *GetTelemetryStoreInstanceResponseBodyDataInstanceInfo {
	s.InstanceId = &v
	return s
}

func (s *GetTelemetryStoreInstanceResponseBodyDataInstanceInfo) Validate() error {
	return dara.Validate(s)
}
