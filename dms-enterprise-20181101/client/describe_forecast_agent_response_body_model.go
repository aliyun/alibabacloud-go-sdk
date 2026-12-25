// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeForecastAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *DescribeForecastAgentResponseBody
	GetErrorCode() *string
	SetHttpStatusCode(v int32) *DescribeForecastAgentResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DescribeForecastAgentResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeForecastAgentResponseBody
	GetRequestId() *string
	SetRoot(v *DescribeForecastAgentResponseBodyRoot) *DescribeForecastAgentResponseBody
	GetRoot() *DescribeForecastAgentResponseBodyRoot
	SetSuccess(v bool) *DescribeForecastAgentResponseBody
	GetSuccess() *bool
}

type DescribeForecastAgentResponseBody struct {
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
	// The error message returned if the request failed.
	//
	// example:
	//
	// UnknownError
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// EE214ECD-4330-503A-82F0-FFB039757DC8
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The Dify-related information.
	Root *DescribeForecastAgentResponseBodyRoot `json:"Root,omitempty" xml:"Root,omitempty" type:"Struct"`
	// Indicates whether the request was successful. Valid values:
	//
	// - **true**: The request was successful.
	//
	// - **false**: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeForecastAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeForecastAgentResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeForecastAgentResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeForecastAgentResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DescribeForecastAgentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeForecastAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeForecastAgentResponseBody) GetRoot() *DescribeForecastAgentResponseBodyRoot {
	return s.Root
}

func (s *DescribeForecastAgentResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeForecastAgentResponseBody) SetErrorCode(v string) *DescribeForecastAgentResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DescribeForecastAgentResponseBody) SetHttpStatusCode(v int32) *DescribeForecastAgentResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DescribeForecastAgentResponseBody) SetMessage(v string) *DescribeForecastAgentResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeForecastAgentResponseBody) SetRequestId(v string) *DescribeForecastAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeForecastAgentResponseBody) SetRoot(v *DescribeForecastAgentResponseBodyRoot) *DescribeForecastAgentResponseBody {
	s.Root = v
	return s
}

func (s *DescribeForecastAgentResponseBody) SetSuccess(v bool) *DescribeForecastAgentResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeForecastAgentResponseBody) Validate() error {
	if s.Root != nil {
		if err := s.Root.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeForecastAgentResponseBodyRoot struct {
	// The current step of the task (PRE_CHECK, TRANSFER_PRECHECK, PREPARE, STRUCT_TRANSFER, STRUCT_MIGRATION, INDEX_MIGRATION, INDEX_TRANSFER, STRUCT_SYNC, FULL_MIGRATION, FULL_TRANSFER, APP_SWITCH, TRANSFER_APP_SWITCH, REVERSE_INCR_SYNC, REVERSE_INCR_TRANSFER, FULL_VALIDATION, FULL_VERIFIER, INCR_LOG_PULL, TRANSFER_INCR_LOG_PULL, INCR_SYNC, INCR_TRANSFER, INCR_VERIFIER, SYNC_PREPARE, TRANSFER_PREPARE, SYNC_INCR_LOG_PULL, CONNECTOR_FULL_SYNC, CONNECTOR_INCR_SYNC).
	//
	// example:
	//
	// PRE_CHECK
	CurrentStep *string `json:"CurrentStep,omitempty" xml:"CurrentStep,omitempty"`
	// The failure message. This field is returned if the creation fails.
	//
	// example:
	//
	// missing parameter: aliyunParentUid
	FailureMessage *string `json:"FailureMessage,omitempty" xml:"FailureMessage,omitempty"`
	// The image version.
	//
	// example:
	//
	// 1.0.0
	ImageVersion *string `json:"ImageVersion,omitempty" xml:"ImageVersion,omitempty"`
	// The unique identifier of the database backup client on the server.
	//
	// example:
	//
	// 1f12594c-c0bf-65d0-bc6a-8d79caeaddb4
	InstanceUuid *string `json:"InstanceUuid,omitempty" xml:"InstanceUuid,omitempty"`
	// The region ID of the DMS service used to invoke this operation. For more information, see [RegionID parameter description](https://help.aliyun.com/document_detail/198107.html).
	//
	// > Select the region closest to your application.
	//
	// example:
	//
	// cn-chengdu
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The status of the Dify instance, such as DEPLOYED (running) or unconfigured.
	//
	// example:
	//
	// DEPLOYED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 238079357365760
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DescribeForecastAgentResponseBodyRoot) String() string {
	return dara.Prettify(s)
}

func (s DescribeForecastAgentResponseBodyRoot) GoString() string {
	return s.String()
}

func (s *DescribeForecastAgentResponseBodyRoot) GetCurrentStep() *string {
	return s.CurrentStep
}

func (s *DescribeForecastAgentResponseBodyRoot) GetFailureMessage() *string {
	return s.FailureMessage
}

func (s *DescribeForecastAgentResponseBodyRoot) GetImageVersion() *string {
	return s.ImageVersion
}

func (s *DescribeForecastAgentResponseBodyRoot) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *DescribeForecastAgentResponseBodyRoot) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeForecastAgentResponseBodyRoot) GetStatus() *string {
	return s.Status
}

func (s *DescribeForecastAgentResponseBodyRoot) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeForecastAgentResponseBodyRoot) SetCurrentStep(v string) *DescribeForecastAgentResponseBodyRoot {
	s.CurrentStep = &v
	return s
}

func (s *DescribeForecastAgentResponseBodyRoot) SetFailureMessage(v string) *DescribeForecastAgentResponseBodyRoot {
	s.FailureMessage = &v
	return s
}

func (s *DescribeForecastAgentResponseBodyRoot) SetImageVersion(v string) *DescribeForecastAgentResponseBodyRoot {
	s.ImageVersion = &v
	return s
}

func (s *DescribeForecastAgentResponseBodyRoot) SetInstanceUuid(v string) *DescribeForecastAgentResponseBodyRoot {
	s.InstanceUuid = &v
	return s
}

func (s *DescribeForecastAgentResponseBodyRoot) SetRegionId(v string) *DescribeForecastAgentResponseBodyRoot {
	s.RegionId = &v
	return s
}

func (s *DescribeForecastAgentResponseBodyRoot) SetStatus(v string) *DescribeForecastAgentResponseBodyRoot {
	s.Status = &v
	return s
}

func (s *DescribeForecastAgentResponseBodyRoot) SetTaskId(v string) *DescribeForecastAgentResponseBodyRoot {
	s.TaskId = &v
	return s
}

func (s *DescribeForecastAgentResponseBodyRoot) Validate() error {
	return dara.Validate(s)
}
