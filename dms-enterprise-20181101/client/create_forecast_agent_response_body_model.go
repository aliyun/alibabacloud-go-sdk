// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateForecastAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *CreateForecastAgentResponseBody
	GetErrorCode() *string
	SetHttpStatusCode(v int32) *CreateForecastAgentResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateForecastAgentResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateForecastAgentResponseBody
	GetRequestId() *string
	SetRoot(v *CreateForecastAgentResponseBodyRoot) *CreateForecastAgentResponseBody
	GetRoot() *CreateForecastAgentResponseBodyRoot
	SetSuccess(v bool) *CreateForecastAgentResponseBody
	GetSuccess() *bool
}

type CreateForecastAgentResponseBody struct {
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
	// The error message returned when the request failed.
	//
	// example:
	//
	// UnknownError
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 427688B8-ADFB-4C4E-9D45-EF5C1FD6****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The Dify-related information.
	Root *CreateForecastAgentResponseBodyRoot `json:"Root,omitempty" xml:"Root,omitempty" type:"Struct"`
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

func (s CreateForecastAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateForecastAgentResponseBody) GoString() string {
	return s.String()
}

func (s *CreateForecastAgentResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateForecastAgentResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateForecastAgentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateForecastAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateForecastAgentResponseBody) GetRoot() *CreateForecastAgentResponseBodyRoot {
	return s.Root
}

func (s *CreateForecastAgentResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateForecastAgentResponseBody) SetErrorCode(v string) *CreateForecastAgentResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateForecastAgentResponseBody) SetHttpStatusCode(v int32) *CreateForecastAgentResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateForecastAgentResponseBody) SetMessage(v string) *CreateForecastAgentResponseBody {
	s.Message = &v
	return s
}

func (s *CreateForecastAgentResponseBody) SetRequestId(v string) *CreateForecastAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateForecastAgentResponseBody) SetRoot(v *CreateForecastAgentResponseBodyRoot) *CreateForecastAgentResponseBody {
	s.Root = v
	return s
}

func (s *CreateForecastAgentResponseBody) SetSuccess(v bool) *CreateForecastAgentResponseBody {
	s.Success = &v
	return s
}

func (s *CreateForecastAgentResponseBody) Validate() error {
	if s.Root != nil {
		if err := s.Root.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateForecastAgentResponseBodyRoot struct {
	// The current step number of the task.
	//
	// example:
	//
	// PRE_CHECK
	CurrentStep *string `json:"CurrentStep,omitempty" xml:"CurrentStep,omitempty"`
	// The failure message. This field is returned when the creation fails.
	//
	// example:
	//
	// missing parameter: aliyunParentUid
	FailureMessage *string `json:"FailureMessage,omitempty" xml:"FailureMessage,omitempty"`
	// The image version.
	//
	// > If you specify an instance ID (`InstanceId`) and the image of the instance is an Alibaba Cloud Marketplace image or a custom image created from an Alibaba Cloud Marketplace image, this parameter must be the same as the `ImageVersion` of the current instance image or left empty.
	//
	// example:
	//
	// 3.5.3.925
	ImageVersion *string `json:"ImageVersion,omitempty" xml:"ImageVersion,omitempty"`
	// The unique identifier of the database backup client on the destination server for restoration.
	//
	// >You can call the [DescribeUniBackupDatabase](~~DescribeUniBackupDatabase~~) operation to obtain this parameter.
	//
	// example:
	//
	// ***
	InstanceUuid *string `json:"InstanceUuid,omitempty" xml:"InstanceUuid,omitempty"`
	// The service region of DMS used to invoke this operation. For valid values, see [RegionID parameter description](https://help.aliyun.com/document_detail/198107.html).
	//
	// > Select the region closest to your application.
	//
	// example:
	//
	// cn-chengdu
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The status of the Dify instance. Valid values: DEPLOYED (running) and unconfigured.
	//
	// example:
	//
	// DEPLOYED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-0002kwya4y5ydqvuof6b
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CreateForecastAgentResponseBodyRoot) String() string {
	return dara.Prettify(s)
}

func (s CreateForecastAgentResponseBodyRoot) GoString() string {
	return s.String()
}

func (s *CreateForecastAgentResponseBodyRoot) GetCurrentStep() *string {
	return s.CurrentStep
}

func (s *CreateForecastAgentResponseBodyRoot) GetFailureMessage() *string {
	return s.FailureMessage
}

func (s *CreateForecastAgentResponseBodyRoot) GetImageVersion() *string {
	return s.ImageVersion
}

func (s *CreateForecastAgentResponseBodyRoot) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *CreateForecastAgentResponseBodyRoot) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateForecastAgentResponseBodyRoot) GetStatus() *string {
	return s.Status
}

func (s *CreateForecastAgentResponseBodyRoot) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateForecastAgentResponseBodyRoot) SetCurrentStep(v string) *CreateForecastAgentResponseBodyRoot {
	s.CurrentStep = &v
	return s
}

func (s *CreateForecastAgentResponseBodyRoot) SetFailureMessage(v string) *CreateForecastAgentResponseBodyRoot {
	s.FailureMessage = &v
	return s
}

func (s *CreateForecastAgentResponseBodyRoot) SetImageVersion(v string) *CreateForecastAgentResponseBodyRoot {
	s.ImageVersion = &v
	return s
}

func (s *CreateForecastAgentResponseBodyRoot) SetInstanceUuid(v string) *CreateForecastAgentResponseBodyRoot {
	s.InstanceUuid = &v
	return s
}

func (s *CreateForecastAgentResponseBodyRoot) SetRegionId(v string) *CreateForecastAgentResponseBodyRoot {
	s.RegionId = &v
	return s
}

func (s *CreateForecastAgentResponseBodyRoot) SetStatus(v string) *CreateForecastAgentResponseBodyRoot {
	s.Status = &v
	return s
}

func (s *CreateForecastAgentResponseBodyRoot) SetTaskId(v string) *CreateForecastAgentResponseBodyRoot {
	s.TaskId = &v
	return s
}

func (s *CreateForecastAgentResponseBodyRoot) Validate() error {
	return dara.Validate(s)
}
