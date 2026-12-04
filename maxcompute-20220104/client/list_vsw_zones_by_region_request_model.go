// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVswZonesByRegionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *ListVswZonesByRegionRequest
	GetRegionId() *string
}

type ListVswZonesByRegionRequest struct {
	// The ID of the region to query. If omitted, the region of the current request is used.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s ListVswZonesByRegionRequest) String() string {
	return dara.Prettify(s)
}

func (s ListVswZonesByRegionRequest) GoString() string {
	return s.String()
}

func (s *ListVswZonesByRegionRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListVswZonesByRegionRequest) SetRegionId(v string) *ListVswZonesByRegionRequest {
	s.RegionId = &v
	return s
}

func (s *ListVswZonesByRegionRequest) Validate() error {
	return dara.Validate(s)
}
