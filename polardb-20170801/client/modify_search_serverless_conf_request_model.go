// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySearchServerlessConfRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *ModifySearchServerlessConfRequest
	GetDBClusterId() *string
	SetScaleMax(v string) *ModifySearchServerlessConfRequest
	GetScaleMax() *string
	SetScaleMin(v string) *ModifySearchServerlessConfRequest
	GetScaleMin() *string
	SetServerlessRuleCpuEnlargeThreshold(v int32) *ModifySearchServerlessConfRequest
	GetServerlessRuleCpuEnlargeThreshold() *int32
	SetServerlessRuleCpuShrinkThreshold(v int32) *ModifySearchServerlessConfRequest
	GetServerlessRuleCpuShrinkThreshold() *int32
	SetServerlessRuleMode(v string) *ModifySearchServerlessConfRequest
	GetServerlessRuleMode() *string
}

type ModifySearchServerlessConfRequest struct {
	// The ID of the parent PolarDB primary cluster. This ID is used to locate the associated Search cluster and is not the Search cluster ID. This operation only manages Search and does not synchronize with DB serverless.
	//
	// This parameter is required.
	//
	// example:
	//
	// pc-bp10gr51qasnl****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The upper limit of additional elastic resources for a single node, in PCUs. This limit does not include defined specifications. The value must be a non-negative number, a multiple of 0.5, greater than or equal to ScaleMin, and less than or equal to the TraditionalScaleMaxThreshold value returned by DescribeSearchServerlessConf. If the feature is enabled and this parameter is not specified, the original value is retained. If the feature is disabled and you want to enable it, you must specify both this parameter and ScaleMin. If you explicitly specify 0 for both this parameter and ScaleMin, a shutdown is performed if the feature is enabled, or the shutdown state is maintained if it is already in a shutdown state.
	//
	// example:
	//
	// 16
	ScaleMax *string `json:"ScaleMax,omitempty" xml:"ScaleMax,omitempty"`
	// The lower limit of additional elastic resources for a single node, in PCUs. This limit does not include defined specifications. The value must be a non-negative number, a multiple of 0.5, and less than or equal to ScaleMax. If the feature is enabled and this parameter is not specified, the original value is retained. If the feature is disabled and you want to enable it, you must specify both this parameter and ScaleMax. If you explicitly specify 0 for both this parameter and ScaleMax, a shutdown is performed if the feature is enabled, or the shutdown state is maintained if it is already in a shutdown state.
	//
	// example:
	//
	// 0
	ScaleMin *string `json:"ScaleMin,omitempty" xml:"ScaleMin,omitempty"`
	// The CPU scale-up threshold, in percentage. The value must be an integer from 0 to 100. The value must be at least 30 percentage points higher than the CPU scale-down threshold. If the feature is enabled and this parameter is not specified, the original value is retained. If the feature is being enabled and this parameter is not specified, the default configurations of the Search enabling flow are used. The default value is 80. The threshold is evaluated based on the elastic rule window and does not indicate that the scale-up is immediately completed when the threshold is reached.
	//
	// example:
	//
	// 80
	ServerlessRuleCpuEnlargeThreshold *int32 `json:"ServerlessRuleCpuEnlargeThreshold,omitempty" xml:"ServerlessRuleCpuEnlargeThreshold,omitempty"`
	// The CPU scale-down threshold, in percentage. The value must be an integer from 0 to 100. The value must be at least 30 percentage points lower than the CPU scale-up threshold. If the feature is enabled and this parameter is not specified, the original value is retained. If the feature is being enabled and this parameter is not specified, the default configurations of the Search enabling flow are used. The default value is 50. The threshold is evaluated based on the elastic rule window and does not indicate that the scale-down is immediately completed when the threshold is reached.
	//
	// example:
	//
	// 50
	ServerlessRuleCpuShrinkThreshold *int32 `json:"ServerlessRuleCpuShrinkThreshold,omitempty" xml:"ServerlessRuleCpuShrinkThreshold,omitempty"`
	// The elastic sensitivity of Search. Valid values: normal (standard) and flexible (sensitive). If the feature is enabled and this parameter is not specified, the original value is retained. If the feature is being enabled and this parameter is not specified, the default configurations of the Search enabling flow are used. This value is saved independently of the database, and automatic synchronization with the database is not performed.
	//
	// example:
	//
	// normal
	ServerlessRuleMode *string `json:"ServerlessRuleMode,omitempty" xml:"ServerlessRuleMode,omitempty"`
}

func (s ModifySearchServerlessConfRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifySearchServerlessConfRequest) GoString() string {
	return s.String()
}

func (s *ModifySearchServerlessConfRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ModifySearchServerlessConfRequest) GetScaleMax() *string {
	return s.ScaleMax
}

func (s *ModifySearchServerlessConfRequest) GetScaleMin() *string {
	return s.ScaleMin
}

func (s *ModifySearchServerlessConfRequest) GetServerlessRuleCpuEnlargeThreshold() *int32 {
	return s.ServerlessRuleCpuEnlargeThreshold
}

func (s *ModifySearchServerlessConfRequest) GetServerlessRuleCpuShrinkThreshold() *int32 {
	return s.ServerlessRuleCpuShrinkThreshold
}

func (s *ModifySearchServerlessConfRequest) GetServerlessRuleMode() *string {
	return s.ServerlessRuleMode
}

func (s *ModifySearchServerlessConfRequest) SetDBClusterId(v string) *ModifySearchServerlessConfRequest {
	s.DBClusterId = &v
	return s
}

func (s *ModifySearchServerlessConfRequest) SetScaleMax(v string) *ModifySearchServerlessConfRequest {
	s.ScaleMax = &v
	return s
}

func (s *ModifySearchServerlessConfRequest) SetScaleMin(v string) *ModifySearchServerlessConfRequest {
	s.ScaleMin = &v
	return s
}

func (s *ModifySearchServerlessConfRequest) SetServerlessRuleCpuEnlargeThreshold(v int32) *ModifySearchServerlessConfRequest {
	s.ServerlessRuleCpuEnlargeThreshold = &v
	return s
}

func (s *ModifySearchServerlessConfRequest) SetServerlessRuleCpuShrinkThreshold(v int32) *ModifySearchServerlessConfRequest {
	s.ServerlessRuleCpuShrinkThreshold = &v
	return s
}

func (s *ModifySearchServerlessConfRequest) SetServerlessRuleMode(v string) *ModifySearchServerlessConfRequest {
	s.ServerlessRuleMode = &v
	return s
}

func (s *ModifySearchServerlessConfRequest) Validate() error {
	return dara.Validate(s)
}
