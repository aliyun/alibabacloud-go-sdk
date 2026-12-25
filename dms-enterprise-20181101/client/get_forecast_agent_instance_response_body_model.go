// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetForecastAgentInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *GetForecastAgentInstanceResponseBody
	GetErrorCode() *string
	SetHttpStatusCode(v int32) *GetForecastAgentInstanceResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetForecastAgentInstanceResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetForecastAgentInstanceResponseBody
	GetRequestId() *string
	SetRoot(v *GetForecastAgentInstanceResponseBodyRoot) *GetForecastAgentInstanceResponseBody
	GetRoot() *GetForecastAgentInstanceResponseBodyRoot
	SetSuccess(v bool) *GetForecastAgentInstanceResponseBody
	GetSuccess() *bool
}

type GetForecastAgentInstanceResponseBody struct {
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
	// 0C1CB646-1DE4-4AD0-B4A4-7D47DD52E931
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The Dify-related information.
	Root *GetForecastAgentInstanceResponseBodyRoot `json:"Root,omitempty" xml:"Root,omitempty" type:"Struct"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetForecastAgentInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetForecastAgentInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *GetForecastAgentInstanceResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetForecastAgentInstanceResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetForecastAgentInstanceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetForecastAgentInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetForecastAgentInstanceResponseBody) GetRoot() *GetForecastAgentInstanceResponseBodyRoot {
	return s.Root
}

func (s *GetForecastAgentInstanceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetForecastAgentInstanceResponseBody) SetErrorCode(v string) *GetForecastAgentInstanceResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBody) SetHttpStatusCode(v int32) *GetForecastAgentInstanceResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBody) SetMessage(v string) *GetForecastAgentInstanceResponseBody {
	s.Message = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBody) SetRequestId(v string) *GetForecastAgentInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBody) SetRoot(v *GetForecastAgentInstanceResponseBodyRoot) *GetForecastAgentInstanceResponseBody {
	s.Root = v
	return s
}

func (s *GetForecastAgentInstanceResponseBody) SetSuccess(v bool) *GetForecastAgentInstanceResponseBody {
	s.Success = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBody) Validate() error {
	if s.Root != nil {
		if err := s.Root.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetForecastAgentInstanceResponseBodyRoot struct {
	// Indicates whether the budget name already exists.
	//
	// example:
	//
	// True
	Exists *bool `json:"Exists,omitempty" xml:"Exists,omitempty"`
	// The instance alias.
	Instances []*GetForecastAgentInstanceResponseBodyRootInstances `json:"Instances,omitempty" xml:"Instances,omitempty" type:"Repeated"`
}

func (s GetForecastAgentInstanceResponseBodyRoot) String() string {
	return dara.Prettify(s)
}

func (s GetForecastAgentInstanceResponseBodyRoot) GoString() string {
	return s.String()
}

func (s *GetForecastAgentInstanceResponseBodyRoot) GetExists() *bool {
	return s.Exists
}

func (s *GetForecastAgentInstanceResponseBodyRoot) GetInstances() []*GetForecastAgentInstanceResponseBodyRootInstances {
	return s.Instances
}

func (s *GetForecastAgentInstanceResponseBodyRoot) SetExists(v bool) *GetForecastAgentInstanceResponseBodyRoot {
	s.Exists = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBodyRoot) SetInstances(v []*GetForecastAgentInstanceResponseBodyRootInstances) *GetForecastAgentInstanceResponseBodyRoot {
	s.Instances = v
	return s
}

func (s *GetForecastAgentInstanceResponseBodyRoot) Validate() error {
	if s.Instances != nil {
		for _, item := range s.Instances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetForecastAgentInstanceResponseBodyRootInstances struct {
	// The current step number of the task.
	//
	// example:
	//
	// PRE_CHECK
	CurrentStep *string `json:"CurrentStep,omitempty" xml:"CurrentStep,omitempty"`
	// The failure message. This field is returned if the creation failed.
	//
	// example:
	//
	// forecast agent provision failed, id
	FailureMessage *string `json:"FailureMessage,omitempty" xml:"FailureMessage,omitempty"`
	// The image version.
	//
	// example:
	//
	// xuanwoali69a-80C320G-20250606-slave0527
	ImageVersion *string `json:"ImageVersion,omitempty" xml:"ImageVersion,omitempty"`
	// The unique identifier of the database backup client on the destination server for restoration.
	//
	// >You can call the [DescribeUniBackupDatabase](~~DescribeUniBackupDatabase~~) operation to obtain this parameter.
	//
	// example:
	//
	// ***
	InstanceUuid *string `json:"InstanceUuid,omitempty" xml:"InstanceUuid,omitempty"`
	// The DMS service region. For valid values, see [RegionID parameter description](https://help.aliyun.com/document_detail/198107.html).
	//
	// > Select the region closest to your application.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The filter condition for task running status groups.
	//
	// example:
	//
	// ON_LINE
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 201806739596800
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GetForecastAgentInstanceResponseBodyRootInstances) String() string {
	return dara.Prettify(s)
}

func (s GetForecastAgentInstanceResponseBodyRootInstances) GoString() string {
	return s.String()
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) GetCurrentStep() *string {
	return s.CurrentStep
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) GetFailureMessage() *string {
	return s.FailureMessage
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) GetImageVersion() *string {
	return s.ImageVersion
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) GetRegionId() *string {
	return s.RegionId
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) GetStatus() *string {
	return s.Status
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) GetTaskId() *string {
	return s.TaskId
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) SetCurrentStep(v string) *GetForecastAgentInstanceResponseBodyRootInstances {
	s.CurrentStep = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) SetFailureMessage(v string) *GetForecastAgentInstanceResponseBodyRootInstances {
	s.FailureMessage = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) SetImageVersion(v string) *GetForecastAgentInstanceResponseBodyRootInstances {
	s.ImageVersion = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) SetInstanceUuid(v string) *GetForecastAgentInstanceResponseBodyRootInstances {
	s.InstanceUuid = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) SetRegionId(v string) *GetForecastAgentInstanceResponseBodyRootInstances {
	s.RegionId = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) SetStatus(v string) *GetForecastAgentInstanceResponseBodyRootInstances {
	s.Status = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) SetTaskId(v string) *GetForecastAgentInstanceResponseBodyRootInstances {
	s.TaskId = &v
	return s
}

func (s *GetForecastAgentInstanceResponseBodyRootInstances) Validate() error {
	return dara.Validate(s)
}
