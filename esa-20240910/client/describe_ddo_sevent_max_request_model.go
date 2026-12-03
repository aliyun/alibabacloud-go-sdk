// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDDoSEventMaxRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *DescribeDDoSEventMaxRequest
	GetEndTime() *string
	SetSiteId(v int64) *DescribeDDoSEventMaxRequest
	GetSiteId() *int64
	SetStartTime(v string) *DescribeDDoSEventMaxRequest
	GetStartTime() *string
}

type DescribeDDoSEventMaxRequest struct {
	// The end time of the query. Specify the time in the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time must be in UTC. The time span between the start time and the end time cannot exceed 31 days. If you do not specify this parameter, the current time is used as the end time.
	//
	// example:
	//
	// 2023-04-10T02:10:10Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The ID of the site. You can call the [ListSites](~~ListSites~~) operation to query the site ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7096621098****
	SiteId *int64 `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
	// The start time of the query. Specify the time in the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time must be in UTC.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2023-02-18T16:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeDDoSEventMaxRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDDoSEventMaxRequest) GoString() string {
	return s.String()
}

func (s *DescribeDDoSEventMaxRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeDDoSEventMaxRequest) GetSiteId() *int64 {
	return s.SiteId
}

func (s *DescribeDDoSEventMaxRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeDDoSEventMaxRequest) SetEndTime(v string) *DescribeDDoSEventMaxRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeDDoSEventMaxRequest) SetSiteId(v int64) *DescribeDDoSEventMaxRequest {
	s.SiteId = &v
	return s
}

func (s *DescribeDDoSEventMaxRequest) SetStartTime(v string) *DescribeDDoSEventMaxRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeDDoSEventMaxRequest) Validate() error {
	return dara.Validate(s)
}
