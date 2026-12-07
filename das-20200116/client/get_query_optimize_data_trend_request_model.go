// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetQueryOptimizeDataTrendRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnd(v string) *GetQueryOptimizeDataTrendRequest
	GetEnd() *string
	SetEngine(v string) *GetQueryOptimizeDataTrendRequest
	GetEngine() *string
	SetInstanceIds(v string) *GetQueryOptimizeDataTrendRequest
	GetInstanceIds() *string
	SetRegion(v string) *GetQueryOptimizeDataTrendRequest
	GetRegion() *string
	SetStart(v string) *GetQueryOptimizeDataTrendRequest
	GetStart() *string
	SetTagNames(v string) *GetQueryOptimizeDataTrendRequest
	GetTagNames() *string
}

type GetQueryOptimizeDataTrendRequest struct {
	// The end time of the query. Specify the time in the UNIX timestamp format. Unit: milliseconds.
	//
	// > The end time must be later than the start time. The latest queryable data is up to 00:00:00 on the current day.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1643040000000
	End *string `json:"End,omitempty" xml:"End,omitempty"`
	// The database engine. Valid values:
	//
	// - **MySQL**
	//
	// - **PolarDBMySQL**
	//
	// - **PostgreSQL**
	//
	// This parameter is required.
	//
	// example:
	//
	// MySQL
	Engine *string `json:"Engine,omitempty" xml:"Engine,omitempty"`
	// The IDs of the instances. Separate multiple instance IDs with commas (,).
	//
	// example:
	//
	// rm-2ze8g2am97624****
	InstanceIds *string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty"`
	// The region where the instances reside. Valid values:
	//
	// - **cn-china**: the Chinese mainland.
	//
	// - **cn-hongkong**: Hong Kong (China).
	//
	// - **ap-southeast-1**: Singapore.
	//
	// This parameter takes effect only when the **InstanceIds*	- request parameter is left empty. If the **InstanceIds*	- request parameter is left empty, data is retrieved based on the region specified by the **Region*	- parameter, and the default region is **cn-china**. If the **InstanceIds*	- request parameter is not empty, data is retrieved based on the region of the first instance specified in **InstanceIds**, regardless of whether the **Region*	- parameter is specified.
	//
	// > For instances created in regions in the Chinese mainland, set this parameter to **cn-china**.
	//
	// example:
	//
	// cn-china
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The start time of the query. Specify the time in the UNIX timestamp format. Unit: milliseconds.
	//
	// > The start time cannot be more than two months earlier than the current time.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1642435200000
	Start *string `json:"Start,omitempty" xml:"Start,omitempty"`
	// The reserved parameter.
	//
	// example:
	//
	// None
	TagNames *string `json:"TagNames,omitempty" xml:"TagNames,omitempty"`
}

func (s GetQueryOptimizeDataTrendRequest) String() string {
	return dara.Prettify(s)
}

func (s GetQueryOptimizeDataTrendRequest) GoString() string {
	return s.String()
}

func (s *GetQueryOptimizeDataTrendRequest) GetEnd() *string {
	return s.End
}

func (s *GetQueryOptimizeDataTrendRequest) GetEngine() *string {
	return s.Engine
}

func (s *GetQueryOptimizeDataTrendRequest) GetInstanceIds() *string {
	return s.InstanceIds
}

func (s *GetQueryOptimizeDataTrendRequest) GetRegion() *string {
	return s.Region
}

func (s *GetQueryOptimizeDataTrendRequest) GetStart() *string {
	return s.Start
}

func (s *GetQueryOptimizeDataTrendRequest) GetTagNames() *string {
	return s.TagNames
}

func (s *GetQueryOptimizeDataTrendRequest) SetEnd(v string) *GetQueryOptimizeDataTrendRequest {
	s.End = &v
	return s
}

func (s *GetQueryOptimizeDataTrendRequest) SetEngine(v string) *GetQueryOptimizeDataTrendRequest {
	s.Engine = &v
	return s
}

func (s *GetQueryOptimizeDataTrendRequest) SetInstanceIds(v string) *GetQueryOptimizeDataTrendRequest {
	s.InstanceIds = &v
	return s
}

func (s *GetQueryOptimizeDataTrendRequest) SetRegion(v string) *GetQueryOptimizeDataTrendRequest {
	s.Region = &v
	return s
}

func (s *GetQueryOptimizeDataTrendRequest) SetStart(v string) *GetQueryOptimizeDataTrendRequest {
	s.Start = &v
	return s
}

func (s *GetQueryOptimizeDataTrendRequest) SetTagNames(v string) *GetQueryOptimizeDataTrendRequest {
	s.TagNames = &v
	return s
}

func (s *GetQueryOptimizeDataTrendRequest) Validate() error {
	return dara.Validate(s)
}
