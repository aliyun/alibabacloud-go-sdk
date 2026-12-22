// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDoctorApplicationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppIds(v []*string) *ListDoctorApplicationsRequest
	GetAppIds() []*string
	SetClusterId(v string) *ListDoctorApplicationsRequest
	GetClusterId() *string
	SetDateTime(v string) *ListDoctorApplicationsRequest
	GetDateTime() *string
	SetMaxResults(v int32) *ListDoctorApplicationsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListDoctorApplicationsRequest
	GetNextToken() *string
	SetOrderBy(v string) *ListDoctorApplicationsRequest
	GetOrderBy() *string
	SetOrderType(v string) *ListDoctorApplicationsRequest
	GetOrderType() *string
	SetQueues(v []*string) *ListDoctorApplicationsRequest
	GetQueues() []*string
	SetRegionId(v string) *ListDoctorApplicationsRequest
	GetRegionId() *string
	SetTypes(v []*string) *ListDoctorApplicationsRequest
	GetTypes() []*string
	SetUsers(v []*string) *ListDoctorApplicationsRequest
	GetUsers() []*string
}

type ListDoctorApplicationsRequest struct {
	// The IDs of the tasks submitted to YARN. This parameter is used to filter the task list.
	//
	// example:
	//
	// ["application_1643475036865_******"]
	AppIds []*string `json:"AppIds,omitempty" xml:"AppIds,omitempty" type:"Repeated"`
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// c-b933c5aac8fe****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The date and time in ISO 8601 format. Example: 2023-01-01 represents January 1, 2023.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2023-01-01
	DateTime *string `json:"DateTime,omitempty" xml:"DateTime,omitempty"`
	// The maximum number of records to return per request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that marks the starting position for reading.
	//
	// example:
	//
	// DD6B1B2A-5837-5237-ABE4-FF0C89568980
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The sort field. Valid values:
	//
	// 1. startTime: the task start time
	//
	// 2. endTime: the task end time
	//
	// 3. vcoreUtilization: the task CPU utilization
	//
	// 4. memUtilization: the task memory utilization
	//
	// 5. vcoreSeconds: the task CPU usage
	//
	// 6. memSeconds: the task memory usage
	//
	// 7. score: the task score
	//
	// example:
	//
	// score
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The sort direction. Valid values:
	//
	// - ASC: ascending order
	//
	// - DESC: descending order
	//
	// example:
	//
	// ASC
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
	// The list of YARN queues to which the tasks were submitted. This parameter is used to filter the task list.
	//
	// example:
	//
	// ["DW"]
	Queues []*string `json:"Queues,omitempty" xml:"Queues,omitempty" type:"Repeated"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The list of engines used for the tasks submitted to YARN. This parameter is used to filter the task list.
	//
	// example:
	//
	// ["SPARK"]
	Types []*string `json:"Types,omitempty" xml:"Types,omitempty" type:"Repeated"`
	// The list of users who submitted the tasks. This parameter is used to filter the task list.
	//
	// example:
	//
	// ["DW"]
	Users []*string `json:"Users,omitempty" xml:"Users,omitempty" type:"Repeated"`
}

func (s ListDoctorApplicationsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDoctorApplicationsRequest) GoString() string {
	return s.String()
}

func (s *ListDoctorApplicationsRequest) GetAppIds() []*string {
	return s.AppIds
}

func (s *ListDoctorApplicationsRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *ListDoctorApplicationsRequest) GetDateTime() *string {
	return s.DateTime
}

func (s *ListDoctorApplicationsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDoctorApplicationsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDoctorApplicationsRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListDoctorApplicationsRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *ListDoctorApplicationsRequest) GetQueues() []*string {
	return s.Queues
}

func (s *ListDoctorApplicationsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListDoctorApplicationsRequest) GetTypes() []*string {
	return s.Types
}

func (s *ListDoctorApplicationsRequest) GetUsers() []*string {
	return s.Users
}

func (s *ListDoctorApplicationsRequest) SetAppIds(v []*string) *ListDoctorApplicationsRequest {
	s.AppIds = v
	return s
}

func (s *ListDoctorApplicationsRequest) SetClusterId(v string) *ListDoctorApplicationsRequest {
	s.ClusterId = &v
	return s
}

func (s *ListDoctorApplicationsRequest) SetDateTime(v string) *ListDoctorApplicationsRequest {
	s.DateTime = &v
	return s
}

func (s *ListDoctorApplicationsRequest) SetMaxResults(v int32) *ListDoctorApplicationsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListDoctorApplicationsRequest) SetNextToken(v string) *ListDoctorApplicationsRequest {
	s.NextToken = &v
	return s
}

func (s *ListDoctorApplicationsRequest) SetOrderBy(v string) *ListDoctorApplicationsRequest {
	s.OrderBy = &v
	return s
}

func (s *ListDoctorApplicationsRequest) SetOrderType(v string) *ListDoctorApplicationsRequest {
	s.OrderType = &v
	return s
}

func (s *ListDoctorApplicationsRequest) SetQueues(v []*string) *ListDoctorApplicationsRequest {
	s.Queues = v
	return s
}

func (s *ListDoctorApplicationsRequest) SetRegionId(v string) *ListDoctorApplicationsRequest {
	s.RegionId = &v
	return s
}

func (s *ListDoctorApplicationsRequest) SetTypes(v []*string) *ListDoctorApplicationsRequest {
	s.Types = v
	return s
}

func (s *ListDoctorApplicationsRequest) SetUsers(v []*string) *ListDoctorApplicationsRequest {
	s.Users = v
	return s
}

func (s *ListDoctorApplicationsRequest) Validate() error {
	return dara.Validate(s)
}
