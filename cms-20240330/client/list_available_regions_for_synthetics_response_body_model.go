// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableRegionsForSyntheticsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRegions(v []*string) *ListAvailableRegionsForSyntheticsResponseBody
	GetRegions() []*string
	SetRequestId(v string) *ListAvailableRegionsForSyntheticsResponseBody
	GetRequestId() *string
}

type ListAvailableRegionsForSyntheticsResponseBody struct {
	// The list of regions supported by synthetic monitoring. If `relatedService` is specified, the regions supported by both synthetic monitoring and all specified services are returned. The list may be empty.
	Regions []*string `json:"regions,omitempty" xml:"regions,omitempty" type:"Repeated"`
	// Id of the request
	//
	// example:
	//
	// 72D1A6B4-9F73-4DE8-8B5C-F4C12A0E998D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListAvailableRegionsForSyntheticsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableRegionsForSyntheticsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAvailableRegionsForSyntheticsResponseBody) GetRegions() []*string {
	return s.Regions
}

func (s *ListAvailableRegionsForSyntheticsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAvailableRegionsForSyntheticsResponseBody) SetRegions(v []*string) *ListAvailableRegionsForSyntheticsResponseBody {
	s.Regions = v
	return s
}

func (s *ListAvailableRegionsForSyntheticsResponseBody) SetRequestId(v string) *ListAvailableRegionsForSyntheticsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAvailableRegionsForSyntheticsResponseBody) Validate() error {
	return dara.Validate(s)
}
