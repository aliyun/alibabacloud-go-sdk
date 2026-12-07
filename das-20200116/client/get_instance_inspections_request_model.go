// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstanceInspectionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetInstanceInspectionsRequest
	GetEndTime() *string
	SetEngine(v string) *GetInstanceInspectionsRequest
	GetEngine() *string
	SetInstanceArea(v string) *GetInstanceInspectionsRequest
	GetInstanceArea() *string
	SetPageNo(v string) *GetInstanceInspectionsRequest
	GetPageNo() *string
	SetPageSize(v string) *GetInstanceInspectionsRequest
	GetPageSize() *string
	SetResourceGroupId(v string) *GetInstanceInspectionsRequest
	GetResourceGroupId() *string
	SetSearchMap(v string) *GetInstanceInspectionsRequest
	GetSearchMap() *string
	SetStartTime(v string) *GetInstanceInspectionsRequest
	GetStartTime() *string
}

type GetInstanceInspectionsRequest struct {
	// The end time of the task. The value is a UNIX timestamp in milliseconds.
	//
	// > The end time must be later than the start time.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1655427625000
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The database engine. Valid values:
	//
	// - **MySQL**
	//
	// - **Redis**
	//
	// - **PolarDB MySQL**
	//
	// This parameter is required.
	//
	// example:
	//
	// MySQL
	Engine *string `json:"Engine,omitempty" xml:"Engine,omitempty"`
	// The database service to which the instance belongs. Valid values:
	//
	// 	- **RDS**: cloud instances.
	//
	// 	- **ECS**: self-managed instances on ECS instances.
	//
	// 	- **IDC**: self-managed instances in data centers.
	//
	// > IDC refers to a user data center.
	//
	// This parameter is required.
	//
	// example:
	//
	// RDS
	InstanceArea *string `json:"InstanceArea,omitempty" xml:"InstanceArea,omitempty"`
	// The page number. The value must be an integer greater than 0 and less than or equal to the maximum value of the Integer data type. Default value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNo *string `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The maximum number of entries per page. Default value: 10.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-aek2eil6npi****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The filter conditions. You can filter data based on the following conditions:
	//
	// - To filter by a single instance ID, use the following format: {"InstanceId":"Instance ID"}.
	//
	// - To filter by multiple instance IDs, use the following format: {"InstanceIds":["Instance ID 1","Instance ID 2"]}. Separate multiple instance IDs with commas (,).
	//
	// - To filter by the region where the instance is located, use the following format: {"region":"Region ID"}.
	//
	// example:
	//
	// {"InstanceId":"rm-bp10usoc1erj7****"}
	SearchMap *string `json:"SearchMap,omitempty" xml:"SearchMap,omitempty"`
	// The start time of the task. The value is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1655416825000
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s GetInstanceInspectionsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceInspectionsRequest) GoString() string {
	return s.String()
}

func (s *GetInstanceInspectionsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetInstanceInspectionsRequest) GetEngine() *string {
	return s.Engine
}

func (s *GetInstanceInspectionsRequest) GetInstanceArea() *string {
	return s.InstanceArea
}

func (s *GetInstanceInspectionsRequest) GetPageNo() *string {
	return s.PageNo
}

func (s *GetInstanceInspectionsRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *GetInstanceInspectionsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *GetInstanceInspectionsRequest) GetSearchMap() *string {
	return s.SearchMap
}

func (s *GetInstanceInspectionsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetInstanceInspectionsRequest) SetEndTime(v string) *GetInstanceInspectionsRequest {
	s.EndTime = &v
	return s
}

func (s *GetInstanceInspectionsRequest) SetEngine(v string) *GetInstanceInspectionsRequest {
	s.Engine = &v
	return s
}

func (s *GetInstanceInspectionsRequest) SetInstanceArea(v string) *GetInstanceInspectionsRequest {
	s.InstanceArea = &v
	return s
}

func (s *GetInstanceInspectionsRequest) SetPageNo(v string) *GetInstanceInspectionsRequest {
	s.PageNo = &v
	return s
}

func (s *GetInstanceInspectionsRequest) SetPageSize(v string) *GetInstanceInspectionsRequest {
	s.PageSize = &v
	return s
}

func (s *GetInstanceInspectionsRequest) SetResourceGroupId(v string) *GetInstanceInspectionsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *GetInstanceInspectionsRequest) SetSearchMap(v string) *GetInstanceInspectionsRequest {
	s.SearchMap = &v
	return s
}

func (s *GetInstanceInspectionsRequest) SetStartTime(v string) *GetInstanceInspectionsRequest {
	s.StartTime = &v
	return s
}

func (s *GetInstanceInspectionsRequest) Validate() error {
	return dara.Validate(s)
}
