// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSearchServerlessConfResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribeSearchServerlessConfResponseBody
	GetDBClusterId() *string
	SetDBSearchClusterId(v string) *DescribeSearchServerlessConfResponseBody
	GetDBSearchClusterId() *string
	SetRequestId(v string) *DescribeSearchServerlessConfResponseBody
	GetRequestId() *string
	SetScaleMax(v string) *DescribeSearchServerlessConfResponseBody
	GetScaleMax() *string
	SetScaleMin(v string) *DescribeSearchServerlessConfResponseBody
	GetScaleMin() *string
	SetServerlessRuleCpuEnlargeThreshold(v int32) *DescribeSearchServerlessConfResponseBody
	GetServerlessRuleCpuEnlargeThreshold() *int32
	SetServerlessRuleCpuShrinkThreshold(v int32) *DescribeSearchServerlessConfResponseBody
	GetServerlessRuleCpuShrinkThreshold() *int32
	SetServerlessRuleMode(v string) *DescribeSearchServerlessConfResponseBody
	GetServerlessRuleMode() *string
	SetSwitchs(v string) *DescribeSearchServerlessConfResponseBody
	GetSwitchs() *string
	SetTraditionalScaleMaxThreshold(v string) *DescribeSearchServerlessConfResponseBody
	GetTraditionalScaleMaxThreshold() *string
}

type DescribeSearchServerlessConfResponseBody struct {
	// The ID of the PolarDB primary cluster to which the Search cluster belongs. This corresponds to the DBClusterId parameter in the request.
	//
	// example:
	//
	// pc-bp10gr51qasnl****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The ID of the Search cluster queried through the association with the PolarDB primary cluster.
	//
	// example:
	//
	// psc-2zeibw6eox3m****
	DBSearchClusterId *string `json:"DBSearchClusterId,omitempty" xml:"DBSearchClusterId,omitempty"`
	// The unique identifier of the request, which is used to locate the request. This is not a background task ID.
	//
	// example:
	//
	// 5E71541A-6007-4DCC-A38A-F872C31FEB45
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The upper limit of additional elastic PCUs per node, in PCUs. This value does not include defined specifications. If the feature is enabled, this value indicates the current saved upper limit of additional elastic PCUs. If the feature is disabled, this value indicates the maximum allowed additional elastic PCUs for the instance, which serves as a reference for enabling the feature. A non-zero value does not indicate that the feature is enabled. Use TraditionalScaleMaxThreshold to validate the upper limit setting during modification.
	//
	// example:
	//
	// 16
	ScaleMax *string `json:"ScaleMax,omitempty" xml:"ScaleMax,omitempty"`
	// The lower limit of additional elastic PCUs per node, in PCUs. This value does not include defined specifications. If the feature is enabled, this value indicates the current saved lower limit of additional elastic PCUs. If the feature is disabled, this value is 0. You cannot determine whether the feature is enabled based solely on this value.
	//
	// example:
	//
	// 0
	ScaleMin *string `json:"ScaleMin,omitempty" xml:"ScaleMin,omitempty"`
	// The current saved CPU scale-up threshold of Search, in percentage. This field may not be returned if the feature is disabled.
	//
	// example:
	//
	// 80
	ServerlessRuleCpuEnlargeThreshold *int32 `json:"ServerlessRuleCpuEnlargeThreshold,omitempty" xml:"ServerlessRuleCpuEnlargeThreshold,omitempty"`
	// The current saved CPU scale-down threshold of Search, in percentage. This field may not be returned if the feature is disabled.
	//
	// example:
	//
	// 50
	ServerlessRuleCpuShrinkThreshold *int32 `json:"ServerlessRuleCpuShrinkThreshold,omitempty" xml:"ServerlessRuleCpuShrinkThreshold,omitempty"`
	// The current saved elastic sensitivity of Search. Valid values: normal: Standard. flexible: Sensitive. This field may not be returned if the feature is disabled.
	//
	// example:
	//
	// normal
	ServerlessRuleMode *string `json:"ServerlessRuleMode,omitempty" xml:"ServerlessRuleMode,omitempty"`
	// The enabling status of Search Serverless. A value of 1 indicates that the feature is enabled. A value of 0 indicates that the feature is disabled or not enabled. This field does not indicate the current PCU usage or the execution status of background tasks.
	//
	// example:
	//
	// 1
	Switchs *string `json:"Switchs,omitempty" xml:"Switchs,omitempty"`
	// The maximum allowed additional elastic PCUs for the current instance, in PCUs. This value does not include defined specifications. This value is returned regardless of whether the feature is enabled or disabled. It is used to validate ScaleMax and does not represent the current configuration value or actual usage. The value is dynamically determined based on global configurations, customer UID policies, and instance configurations. Instance configurations have the highest priority.
	//
	// example:
	//
	// 28
	TraditionalScaleMaxThreshold *string `json:"TraditionalScaleMaxThreshold,omitempty" xml:"TraditionalScaleMaxThreshold,omitempty"`
}

func (s DescribeSearchServerlessConfResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSearchServerlessConfResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSearchServerlessConfResponseBody) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeSearchServerlessConfResponseBody) GetDBSearchClusterId() *string {
	return s.DBSearchClusterId
}

func (s *DescribeSearchServerlessConfResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSearchServerlessConfResponseBody) GetScaleMax() *string {
	return s.ScaleMax
}

func (s *DescribeSearchServerlessConfResponseBody) GetScaleMin() *string {
	return s.ScaleMin
}

func (s *DescribeSearchServerlessConfResponseBody) GetServerlessRuleCpuEnlargeThreshold() *int32 {
	return s.ServerlessRuleCpuEnlargeThreshold
}

func (s *DescribeSearchServerlessConfResponseBody) GetServerlessRuleCpuShrinkThreshold() *int32 {
	return s.ServerlessRuleCpuShrinkThreshold
}

func (s *DescribeSearchServerlessConfResponseBody) GetServerlessRuleMode() *string {
	return s.ServerlessRuleMode
}

func (s *DescribeSearchServerlessConfResponseBody) GetSwitchs() *string {
	return s.Switchs
}

func (s *DescribeSearchServerlessConfResponseBody) GetTraditionalScaleMaxThreshold() *string {
	return s.TraditionalScaleMaxThreshold
}

func (s *DescribeSearchServerlessConfResponseBody) SetDBClusterId(v string) *DescribeSearchServerlessConfResponseBody {
	s.DBClusterId = &v
	return s
}

func (s *DescribeSearchServerlessConfResponseBody) SetDBSearchClusterId(v string) *DescribeSearchServerlessConfResponseBody {
	s.DBSearchClusterId = &v
	return s
}

func (s *DescribeSearchServerlessConfResponseBody) SetRequestId(v string) *DescribeSearchServerlessConfResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSearchServerlessConfResponseBody) SetScaleMax(v string) *DescribeSearchServerlessConfResponseBody {
	s.ScaleMax = &v
	return s
}

func (s *DescribeSearchServerlessConfResponseBody) SetScaleMin(v string) *DescribeSearchServerlessConfResponseBody {
	s.ScaleMin = &v
	return s
}

func (s *DescribeSearchServerlessConfResponseBody) SetServerlessRuleCpuEnlargeThreshold(v int32) *DescribeSearchServerlessConfResponseBody {
	s.ServerlessRuleCpuEnlargeThreshold = &v
	return s
}

func (s *DescribeSearchServerlessConfResponseBody) SetServerlessRuleCpuShrinkThreshold(v int32) *DescribeSearchServerlessConfResponseBody {
	s.ServerlessRuleCpuShrinkThreshold = &v
	return s
}

func (s *DescribeSearchServerlessConfResponseBody) SetServerlessRuleMode(v string) *DescribeSearchServerlessConfResponseBody {
	s.ServerlessRuleMode = &v
	return s
}

func (s *DescribeSearchServerlessConfResponseBody) SetSwitchs(v string) *DescribeSearchServerlessConfResponseBody {
	s.Switchs = &v
	return s
}

func (s *DescribeSearchServerlessConfResponseBody) SetTraditionalScaleMaxThreshold(v string) *DescribeSearchServerlessConfResponseBody {
	s.TraditionalScaleMaxThreshold = &v
	return s
}

func (s *DescribeSearchServerlessConfResponseBody) Validate() error {
	return dara.Validate(s)
}
