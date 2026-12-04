// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVswZonesByRegionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*string) *ListVswZonesByRegionResponseBody
	GetData() []*string
	SetRequestId(v string) *ListVswZonesByRegionResponseBody
	GetRequestId() *string
}

type ListVswZonesByRegionResponseBody struct {
	// The list of vSwitch zone IDs supported in the specified region.
	Data []*string `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot exceptions.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListVswZonesByRegionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListVswZonesByRegionResponseBody) GoString() string {
	return s.String()
}

func (s *ListVswZonesByRegionResponseBody) GetData() []*string {
	return s.Data
}

func (s *ListVswZonesByRegionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListVswZonesByRegionResponseBody) SetData(v []*string) *ListVswZonesByRegionResponseBody {
	s.Data = v
	return s
}

func (s *ListVswZonesByRegionResponseBody) SetRequestId(v string) *ListVswZonesByRegionResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListVswZonesByRegionResponseBody) Validate() error {
	return dara.Validate(s)
}
