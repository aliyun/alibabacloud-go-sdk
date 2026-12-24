// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitTelemetryStoreInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *InitTelemetryStoreInstanceResponseBody
	GetCode() *string
	SetData(v *InitTelemetryStoreInstanceResponseBodyData) *InitTelemetryStoreInstanceResponseBody
	GetData() *InitTelemetryStoreInstanceResponseBodyData
	SetErrorMessage(v string) *InitTelemetryStoreInstanceResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *InitTelemetryStoreInstanceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *InitTelemetryStoreInstanceResponseBody
	GetSuccess() *bool
}

type InitTelemetryStoreInstanceResponseBody struct {
	// The business error code. This parameter is usually empty or not returned when the request is successful.
	//
	// example:
	//
	// Telemetry.InvalidParams
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The underlying Simple Log Service and observability storage instance status.
	Data *InitTelemetryStoreInstanceResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The business error message. This parameter is usually empty or not returned when the request is successful. The specific language is affected by `locale`.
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
	// Indicates whether the request is processed successfully. `true` indicates success. `false` indicates failure.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s InitTelemetryStoreInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s InitTelemetryStoreInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *InitTelemetryStoreInstanceResponseBody) GetCode() *string {
	return s.Code
}

func (s *InitTelemetryStoreInstanceResponseBody) GetData() *InitTelemetryStoreInstanceResponseBodyData {
	return s.Data
}

func (s *InitTelemetryStoreInstanceResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *InitTelemetryStoreInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *InitTelemetryStoreInstanceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *InitTelemetryStoreInstanceResponseBody) SetCode(v string) *InitTelemetryStoreInstanceResponseBody {
	s.Code = &v
	return s
}

func (s *InitTelemetryStoreInstanceResponseBody) SetData(v *InitTelemetryStoreInstanceResponseBodyData) *InitTelemetryStoreInstanceResponseBody {
	s.Data = v
	return s
}

func (s *InitTelemetryStoreInstanceResponseBody) SetErrorMessage(v string) *InitTelemetryStoreInstanceResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *InitTelemetryStoreInstanceResponseBody) SetRequestId(v string) *InitTelemetryStoreInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *InitTelemetryStoreInstanceResponseBody) SetSuccess(v bool) *InitTelemetryStoreInstanceResponseBody {
	s.Success = &v
	return s
}

func (s *InitTelemetryStoreInstanceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type InitTelemetryStoreInstanceResponseBodyData struct {
	// The storage instance information. This parameter can be empty when the instance is not ready.
	InstanceInfo *InitTelemetryStoreInstanceResponseBodyDataInstanceInfo `json:"instanceInfo,omitempty" xml:"instanceInfo,omitempty" type:"Struct"`
	// The storage instance status. Valid values: `NotExist` (no instance is found), `NotReady` (the instance is in initialization or is temporarily unqueryable), and `Ready` (the instance is ready). This parameter may be empty when the underlying service is not activated.
	//
	// example:
	//
	// Ready
	InstanceStatus *string `json:"instanceStatus,omitempty" xml:"instanceStatus,omitempty"`
	// Indicates whether Simple Log Service is activated. If the value is `false`, activate Simple Log Service first. This status does not indicate that the log delivery switch for the workspace is enabled.
	//
	// example:
	//
	// true
	ServiceOpenStatus *bool `json:"serviceOpenStatus,omitempty" xml:"serviceOpenStatus,omitempty"`
}

func (s InitTelemetryStoreInstanceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s InitTelemetryStoreInstanceResponseBodyData) GoString() string {
	return s.String()
}

func (s *InitTelemetryStoreInstanceResponseBodyData) GetInstanceInfo() *InitTelemetryStoreInstanceResponseBodyDataInstanceInfo {
	return s.InstanceInfo
}

func (s *InitTelemetryStoreInstanceResponseBodyData) GetInstanceStatus() *string {
	return s.InstanceStatus
}

func (s *InitTelemetryStoreInstanceResponseBodyData) GetServiceOpenStatus() *bool {
	return s.ServiceOpenStatus
}

func (s *InitTelemetryStoreInstanceResponseBodyData) SetInstanceInfo(v *InitTelemetryStoreInstanceResponseBodyDataInstanceInfo) *InitTelemetryStoreInstanceResponseBodyData {
	s.InstanceInfo = v
	return s
}

func (s *InitTelemetryStoreInstanceResponseBodyData) SetInstanceStatus(v string) *InitTelemetryStoreInstanceResponseBodyData {
	s.InstanceStatus = &v
	return s
}

func (s *InitTelemetryStoreInstanceResponseBodyData) SetServiceOpenStatus(v bool) *InitTelemetryStoreInstanceResponseBodyData {
	s.ServiceOpenStatus = &v
	return s
}

func (s *InitTelemetryStoreInstanceResponseBodyData) Validate() error {
	if s.InstanceInfo != nil {
		if err := s.InstanceInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type InitTelemetryStoreInstanceResponseBodyDataInstanceInfo struct {
	// The storage instance ID. In Simple Log Service scenarios, the format is `project/logstore`.
	//
	// example:
	//
	// example-project/bailian-model-audit-log
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
}

func (s InitTelemetryStoreInstanceResponseBodyDataInstanceInfo) String() string {
	return dara.Prettify(s)
}

func (s InitTelemetryStoreInstanceResponseBodyDataInstanceInfo) GoString() string {
	return s.String()
}

func (s *InitTelemetryStoreInstanceResponseBodyDataInstanceInfo) GetInstanceId() *string {
	return s.InstanceId
}

func (s *InitTelemetryStoreInstanceResponseBodyDataInstanceInfo) SetInstanceId(v string) *InitTelemetryStoreInstanceResponseBodyDataInstanceInfo {
	s.InstanceId = &v
	return s
}

func (s *InitTelemetryStoreInstanceResponseBodyDataInstanceInfo) Validate() error {
	return dara.Validate(s)
}
