// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWafQuotaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPaths(v string) *GetWafQuotaRequest
	GetPaths() *string
}

type GetWafQuotaRequest struct {
	// The paths of WAF quotas. Examples:
	//
	// 	- managed_rules_group: the quota for WAF managed rule groups.
	//
	// 	- list: the quota for custom lists.
	//
	// 	- page: the quota for custom response pages.
	//
	// 	- scene_policy: the quota for scenario-specific protection.
	//
	// > When you call this operation, Paths is a required parameter. If this parameter is not provided, the API returns InvalidParameter (400), which indicates that the input parameter validation failed.
	//
	// example:
	//
	// page
	Paths *string `json:"Paths,omitempty" xml:"Paths,omitempty"`
}

func (s GetWafQuotaRequest) String() string {
	return dara.Prettify(s)
}

func (s GetWafQuotaRequest) GoString() string {
	return s.String()
}

func (s *GetWafQuotaRequest) GetPaths() *string {
	return s.Paths
}

func (s *GetWafQuotaRequest) SetPaths(v string) *GetWafQuotaRequest {
	s.Paths = &v
	return s
}

func (s *GetWafQuotaRequest) Validate() error {
	return dara.Validate(s)
}
