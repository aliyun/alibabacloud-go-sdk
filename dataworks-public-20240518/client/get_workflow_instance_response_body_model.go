// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkflowInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetWorkflowInstanceResponseBody
	GetRequestId() *string
	SetWorkflowInstance(v *GetWorkflowInstanceResponseBodyWorkflowInstance) *GetWorkflowInstanceResponseBody
	GetWorkflowInstance() *GetWorkflowInstanceResponseBodyWorkflowInstance
}

type GetWorkflowInstanceResponseBody struct {
	// The ID of the request. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 22C97E95-F023-56B5-8852-B1A77A17XXXX
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The details of the workflow instance.
	WorkflowInstance *GetWorkflowInstanceResponseBodyWorkflowInstance `json:"WorkflowInstance,omitempty" xml:"WorkflowInstance,omitempty" type:"Struct"`
}

func (s GetWorkflowInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetWorkflowInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *GetWorkflowInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetWorkflowInstanceResponseBody) GetWorkflowInstance() *GetWorkflowInstanceResponseBodyWorkflowInstance {
	return s.WorkflowInstance
}

func (s *GetWorkflowInstanceResponseBody) SetRequestId(v string) *GetWorkflowInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetWorkflowInstanceResponseBody) SetWorkflowInstance(v *GetWorkflowInstanceResponseBodyWorkflowInstance) *GetWorkflowInstanceResponseBody {
	s.WorkflowInstance = v
	return s
}

func (s *GetWorkflowInstanceResponseBody) Validate() error {
	if s.WorkflowInstance != nil {
		if err := s.WorkflowInstance.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkflowInstanceResponseBodyWorkflowInstance struct {
	// The business date. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1710239005403
	BizDate *int64 `json:"BizDate,omitempty" xml:"BizDate,omitempty"`
	// The time when the workflow instance was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1710239005403
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The account ID of the user who created the workflow instance.
	//
	// example:
	//
	// 1000
	CreateUser *string `json:"CreateUser,omitempty" xml:"CreateUser,omitempty"`
	// The project environment. Valid values:
	//
	// - Prod: Production.
	//
	// - Dev: Development.
	//
	// example:
	//
	// Prod
	EnvType *string `json:"EnvType,omitempty" xml:"EnvType,omitempty"`
	// The time when the workflow instance finished running. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1710239005403
	FinishedTime *int64 `json:"FinishedTime,omitempty" xml:"FinishedTime,omitempty"`
	// The unique identifier of the workflow instance.
	//
	// example:
	//
	// 1234
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The time when the workflow instance was last modified. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1710239005403
	ModifyTime *int64 `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The account ID of the user who last modified the workflow instance.
	//
	// example:
	//
	// 1000
	ModifyUser *string `json:"ModifyUser,omitempty" xml:"ModifyUser,omitempty"`
	// The name.
	//
	// example:
	//
	// WorkInstance1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The account ID of the workflow owner.
	//
	// example:
	//
	// 1000
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The ID of the DataWorks workspace.
	//
	// example:
	//
	// 100
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The time when the workflow instance started running. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1710239005403
	StartedTime *int64 `json:"StartedTime,omitempty" xml:"StartedTime,omitempty"`
	// The running status of the workflow instance. Valid values:
	//
	// - NotRun: Not run.
	//
	// - Running: Running.
	//
	// - WaitTime: Waiting for the trigger time.
	//
	// - CheckingCondition: Checking branch conditions.
	//
	// - WaitResource: Waiting for resources.
	//
	// - Failure: Failed.
	//
	// - Success: Successful.
	//
	// - Checking: Submitted for data quality check.
	//
	// example:
	//
	// Success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The task tags.
	Tags []*GetWorkflowInstanceResponseBodyWorkflowInstanceTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The type of the workflow instance. Valid values:
	//
	// - Normal: Periodic scheduling.
	//
	// - Manual: Manual task.
	//
	// - SmokeTest: Smoke test.
	//
	// - SupplementData: Data backfill.
	//
	// - ManualWorkflow: Manual workflow.
	//
	// - TriggerWorkflow: Triggered workflow.
	//
	// example:
	//
	// Normal
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The unified workflow instance ID. The value of this field is the same for all workflow instances within a specific business date under a single trigger.
	//
	// example:
	//
	// 1234
	UnifiedWorkflowInstanceId *int64 `json:"UnifiedWorkflowInstanceId,omitempty" xml:"UnifiedWorkflowInstanceId,omitempty"`
	// The ID of the workflow to which the instance belongs.
	//
	// example:
	//
	// 1234
	WorkflowId *int64 `json:"WorkflowId,omitempty" xml:"WorkflowId,omitempty"`
	// The workflow parameters.
	//
	// example:
	//
	// Periodic workflow:
	//
	// key1=value1 key2=value2
	//
	// Manual workflow:
	//
	// {"key1":"value1", "key2": "value2"}
	WorkflowParameters *string `json:"WorkflowParameters,omitempty" xml:"WorkflowParameters,omitempty"`
	// The task instance ID corresponding to the workflow instance.
	//
	// example:
	//
	// 1234
	WorkflowTaskInstanceId *int64 `json:"WorkflowTaskInstanceId,omitempty" xml:"WorkflowTaskInstanceId,omitempty"`
}

func (s GetWorkflowInstanceResponseBodyWorkflowInstance) String() string {
	return dara.Prettify(s)
}

func (s GetWorkflowInstanceResponseBodyWorkflowInstance) GoString() string {
	return s.String()
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetBizDate() *int64 {
	return s.BizDate
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetCreateUser() *string {
	return s.CreateUser
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetEnvType() *string {
	return s.EnvType
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetFinishedTime() *int64 {
	return s.FinishedTime
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetId() *int64 {
	return s.Id
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetModifyTime() *int64 {
	return s.ModifyTime
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetModifyUser() *string {
	return s.ModifyUser
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetName() *string {
	return s.Name
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetOwner() *string {
	return s.Owner
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetStartedTime() *int64 {
	return s.StartedTime
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetStatus() *string {
	return s.Status
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetTags() []*GetWorkflowInstanceResponseBodyWorkflowInstanceTags {
	return s.Tags
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetType() *string {
	return s.Type
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetUnifiedWorkflowInstanceId() *int64 {
	return s.UnifiedWorkflowInstanceId
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetWorkflowId() *int64 {
	return s.WorkflowId
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetWorkflowParameters() *string {
	return s.WorkflowParameters
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) GetWorkflowTaskInstanceId() *int64 {
	return s.WorkflowTaskInstanceId
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetBizDate(v int64) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.BizDate = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetCreateTime(v int64) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.CreateTime = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetCreateUser(v string) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.CreateUser = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetEnvType(v string) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.EnvType = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetFinishedTime(v int64) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.FinishedTime = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetId(v int64) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.Id = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetModifyTime(v int64) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.ModifyTime = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetModifyUser(v string) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.ModifyUser = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetName(v string) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.Name = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetOwner(v string) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.Owner = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetProjectId(v int64) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.ProjectId = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetStartedTime(v int64) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.StartedTime = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetStatus(v string) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.Status = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetTags(v []*GetWorkflowInstanceResponseBodyWorkflowInstanceTags) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.Tags = v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetType(v string) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.Type = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetUnifiedWorkflowInstanceId(v int64) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.UnifiedWorkflowInstanceId = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetWorkflowId(v int64) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.WorkflowId = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetWorkflowParameters(v string) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.WorkflowParameters = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) SetWorkflowTaskInstanceId(v int64) *GetWorkflowInstanceResponseBodyWorkflowInstance {
	s.WorkflowTaskInstanceId = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstance) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkflowInstanceResponseBodyWorkflowInstanceTags struct {
	// The tag key.
	//
	// example:
	//
	// key1
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// value1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetWorkflowInstanceResponseBodyWorkflowInstanceTags) String() string {
	return dara.Prettify(s)
}

func (s GetWorkflowInstanceResponseBodyWorkflowInstanceTags) GoString() string {
	return s.String()
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstanceTags) GetKey() *string {
	return s.Key
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstanceTags) GetValue() *string {
	return s.Value
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstanceTags) SetKey(v string) *GetWorkflowInstanceResponseBodyWorkflowInstanceTags {
	s.Key = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstanceTags) SetValue(v string) *GetWorkflowInstanceResponseBodyWorkflowInstanceTags {
	s.Value = &v
	return s
}

func (s *GetWorkflowInstanceResponseBodyWorkflowInstanceTags) Validate() error {
	return dara.Validate(s)
}
