// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMmsNetworkBandwidthRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *GetMmsNetworkBandwidthRequest
	GetEndTime() *int64
	SetNetworklink(v string) *GetMmsNetworkBandwidthRequest
	GetNetworklink() *string
	SetStartTime(v int64) *GetMmsNetworkBandwidthRequest
	GetStartTime() *int64
}

type GetMmsNetworkBandwidthRequest struct {
	// The end time of the query, specified as a UNIX timestamp in seconds. The value must be greater than the startTime value, and the interval between the start time and the end time cannot exceed 12 hours.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1744276200
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The NetworkLink used by the current user\"s data source, in the format of VPC ID:region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-uf6k8qhqykigh8xv1qbe8:cn-shanghai
	Networklink *string `json:"networklink,omitempty" xml:"networklink,omitempty"`
	// The start time of the query, specified as a UNIX timestamp in seconds. The value must be less than the endTime value, and the interval between the start time and the end time cannot exceed 12 hours.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1744272600
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
}

func (s GetMmsNetworkBandwidthRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMmsNetworkBandwidthRequest) GoString() string {
	return s.String()
}

func (s *GetMmsNetworkBandwidthRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetMmsNetworkBandwidthRequest) GetNetworklink() *string {
	return s.Networklink
}

func (s *GetMmsNetworkBandwidthRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *GetMmsNetworkBandwidthRequest) SetEndTime(v int64) *GetMmsNetworkBandwidthRequest {
	s.EndTime = &v
	return s
}

func (s *GetMmsNetworkBandwidthRequest) SetNetworklink(v string) *GetMmsNetworkBandwidthRequest {
	s.Networklink = &v
	return s
}

func (s *GetMmsNetworkBandwidthRequest) SetStartTime(v int64) *GetMmsNetworkBandwidthRequest {
	s.StartTime = &v
	return s
}

func (s *GetMmsNetworkBandwidthRequest) Validate() error {
	return dara.Validate(s)
}
