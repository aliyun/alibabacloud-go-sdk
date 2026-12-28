// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIntelligentGuardTaskInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeIntelligentGuardTaskInstanceResponseBody
	GetCode() *string
	SetData(v []*DescribeIntelligentGuardTaskInstanceResponseBodyData) *DescribeIntelligentGuardTaskInstanceResponseBody
	GetData() []*DescribeIntelligentGuardTaskInstanceResponseBodyData
	SetMessage(v string) *DescribeIntelligentGuardTaskInstanceResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeIntelligentGuardTaskInstanceResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeIntelligentGuardTaskInstanceResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeIntelligentGuardTaskInstanceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeIntelligentGuardTaskInstanceResponseBody
	GetSuccess() *bool
	SetTotal(v int32) *DescribeIntelligentGuardTaskInstanceResponseBody
	GetTotal() *int32
}

type DescribeIntelligentGuardTaskInstanceResponseBody struct {
	// The business status code. The value is `200` if the query is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The list of instances protected by the intelligent protection task returned on the current page. Each record contains the instance information and the task status for each protection type.
	Data []*DescribeIntelligentGuardTaskInstanceResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The message returned by the API. The value is `success` if the query is successful.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number returned in the current query.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned per page in the current query. The instance IDs are deduplicated.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// a53b79dc-b3fd-4f70-825d-d4421038234b
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the query is successful. A value of `true` indicates success, and a value of `false` indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of instances that meet the filter conditions. The instance IDs are deduplicated.
	//
	// example:
	//
	// 1
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s DescribeIntelligentGuardTaskInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntelligentGuardTaskInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) GetData() []*DescribeIntelligentGuardTaskInstanceResponseBodyData {
	return s.Data
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) SetCode(v string) *DescribeIntelligentGuardTaskInstanceResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) SetData(v []*DescribeIntelligentGuardTaskInstanceResponseBodyData) *DescribeIntelligentGuardTaskInstanceResponseBody {
	s.Data = v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) SetMessage(v string) *DescribeIntelligentGuardTaskInstanceResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) SetPageNumber(v int32) *DescribeIntelligentGuardTaskInstanceResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) SetPageSize(v int32) *DescribeIntelligentGuardTaskInstanceResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) SetRequestId(v string) *DescribeIntelligentGuardTaskInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) SetSuccess(v bool) *DescribeIntelligentGuardTaskInstanceResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) SetTotal(v int32) *DescribeIntelligentGuardTaskInstanceResponseBody {
	s.Total = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeIntelligentGuardTaskInstanceResponseBodyData struct {
	// The category of the Alibaba Cloud service to which the instance belongs.
	//
	// example:
	//
	// eip
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The description of the instance recorded when the instance is added to the intelligent protection task.
	//
	// example:
	//
	// Elastic IP address for the service entry point
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The list of protection statuses for the instance under the task. Each item corresponds to a protection type.
	GuardStatus []*DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus `json:"GuardStatus,omitempty" xml:"GuardStatus,omitempty" type:"Repeated"`
	// The ID of the instance protected by the intelligent protection task.
	//
	// example:
	//
	// eip-bp1example00000000000
	Instance *string `json:"Instance,omitempty" xml:"Instance,omitempty"`
	// The ID of the region where the instance resides.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID (UUID) of the intelligent protection task to which the instance belongs. You can use this value as the `TaskId` in a query request.
	//
	// example:
	//
	// 2fdcdb67-1d4c-4182-b5fe-0c13bb870ec4
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DescribeIntelligentGuardTaskInstanceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntelligentGuardTaskInstanceResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) GetCategory() *string {
	return s.Category
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) GetGuardStatus() []*DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus {
	return s.GuardStatus
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) GetInstance() *string {
	return s.Instance
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) SetCategory(v string) *DescribeIntelligentGuardTaskInstanceResponseBodyData {
	s.Category = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) SetDescription(v string) *DescribeIntelligentGuardTaskInstanceResponseBodyData {
	s.Description = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) SetGuardStatus(v []*DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus) *DescribeIntelligentGuardTaskInstanceResponseBodyData {
	s.GuardStatus = v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) SetInstance(v string) *DescribeIntelligentGuardTaskInstanceResponseBodyData {
	s.Instance = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) SetRegionId(v string) *DescribeIntelligentGuardTaskInstanceResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) SetTaskId(v string) *DescribeIntelligentGuardTaskInstanceResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyData) Validate() error {
	if s.GuardStatus != nil {
		for _, item := range s.GuardStatus {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus struct {
	// The identifier of the protection type corresponding to the status record.
	//
	// example:
	//
	// NetOutRatePercentageRaise
	GuardType *string `json:"GuardType,omitempty" xml:"GuardType,omitempty"`
	// The ID of the downstream protection job corresponding to the protection type.
	//
	// example:
	//
	// 123ab4c56d789e012f34ab567cdefa8b
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The task status of the protection type. A value of `running` indicates that the task is running, `stop` indicates that the task is stopped, and `fail` indicates that the task failed.
	//
	// example:
	//
	// running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus) GoString() string {
	return s.String()
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus) GetGuardType() *string {
	return s.GuardType
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus) GetJobId() *string {
	return s.JobId
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus) GetStatus() *string {
	return s.Status
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus) SetGuardType(v string) *DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus {
	s.GuardType = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus) SetJobId(v string) *DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus {
	s.JobId = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus) SetStatus(v string) *DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus {
	s.Status = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponseBodyDataGuardStatus) Validate() error {
	return dara.Validate(s)
}
