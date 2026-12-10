// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableMetricRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *DisableMetricRulesRequest
	GetClientToken() *string
	SetDryRun(v bool) *DisableMetricRulesRequest
	GetDryRun() *bool
	SetRegionId(v string) *DisableMetricRulesRequest
	GetRegionId() *string
	SetRuleId(v []*string) *DisableMetricRulesRequest
	GetRuleId() []*string
}

type DisableMetricRulesRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can generate the value from your client. Make sure that the value is unique across different requests. The ClientToken parameter can contain only ASCII characters and cannot exceed 64 characters in length. For more information, see How to ensure idempotence.
	//
	// example:
	//
	// 6868E9A1-56E6-5FD7-9684-E2963BBAFB5F
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run of the request. Valid values:
	//
	// - **true**: performs a dry run and does not bind a security group to the instance. The system checks whether the required parameters are specified, the request format is valid, and the service limits are met. If the request fails the dry run, an error is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the request passes the check, the system returns an HTTP 2xx status code and performs the operation.
	//
	// example:
	//
	// false
	DryRun   *bool   `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the alert rule.
	//
	// This parameter is required.
	RuleId []*string `json:"RuleId,omitempty" xml:"RuleId,omitempty" type:"Repeated"`
}

func (s DisableMetricRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableMetricRulesRequest) GoString() string {
	return s.String()
}

func (s *DisableMetricRulesRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DisableMetricRulesRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DisableMetricRulesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DisableMetricRulesRequest) GetRuleId() []*string {
	return s.RuleId
}

func (s *DisableMetricRulesRequest) SetClientToken(v string) *DisableMetricRulesRequest {
	s.ClientToken = &v
	return s
}

func (s *DisableMetricRulesRequest) SetDryRun(v bool) *DisableMetricRulesRequest {
	s.DryRun = &v
	return s
}

func (s *DisableMetricRulesRequest) SetRegionId(v string) *DisableMetricRulesRequest {
	s.RegionId = &v
	return s
}

func (s *DisableMetricRulesRequest) SetRuleId(v []*string) *DisableMetricRulesRequest {
	s.RuleId = v
	return s
}

func (s *DisableMetricRulesRequest) Validate() error {
	return dara.Validate(s)
}
