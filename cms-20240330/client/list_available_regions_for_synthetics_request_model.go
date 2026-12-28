// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableRegionsForSyntheticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRelatedService(v string) *ListAvailableRegionsForSyntheticsRequest
	GetRelatedService() *string
}

type ListAvailableRegionsForSyntheticsRequest struct {
	// The identifier of the associated service, which is used to filter the regions available for synthetic monitoring. Separate multiple identifiers with commas (`,`). The returned list of regions depends on the service configuration and may be empty.
	//
	// example:
	//
	// CMS
	RelatedService *string `json:"relatedService,omitempty" xml:"relatedService,omitempty"`
}

func (s ListAvailableRegionsForSyntheticsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableRegionsForSyntheticsRequest) GoString() string {
	return s.String()
}

func (s *ListAvailableRegionsForSyntheticsRequest) GetRelatedService() *string {
	return s.RelatedService
}

func (s *ListAvailableRegionsForSyntheticsRequest) SetRelatedService(v string) *ListAvailableRegionsForSyntheticsRequest {
	s.RelatedService = &v
	return s
}

func (s *ListAvailableRegionsForSyntheticsRequest) Validate() error {
	return dara.Validate(s)
}
