// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGatewayElasticPolicyShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptLanguage(v string) *UpdateGatewayElasticPolicyShrinkRequest
	GetAcceptLanguage() *string
	SetElastic(v bool) *UpdateGatewayElasticPolicyShrinkRequest
	GetElastic() *bool
	SetElasticType(v string) *UpdateGatewayElasticPolicyShrinkRequest
	GetElasticType() *string
	SetEnableScaleTimePolicyListShrink(v string) *UpdateGatewayElasticPolicyShrinkRequest
	GetEnableScaleTimePolicyListShrink() *string
	SetGatewayUniqueId(v string) *UpdateGatewayElasticPolicyShrinkRequest
	GetGatewayUniqueId() *string
	SetLoadWarningThreshold(v bool) *UpdateGatewayElasticPolicyShrinkRequest
	GetLoadWarningThreshold() *bool
	SetMaxReplica(v int32) *UpdateGatewayElasticPolicyShrinkRequest
	GetMaxReplica() *int32
	SetTimePolicyListShrink(v string) *UpdateGatewayElasticPolicyShrinkRequest
	GetTimePolicyListShrink() *string
}

type UpdateGatewayElasticPolicyShrinkRequest struct {
	// The language of the response. A value of zh indicates Chinese, and a value of en indicates English. Default value: zh.
	//
	// example:
	//
	// zh
	AcceptLanguage *string `json:"AcceptLanguage,omitempty" xml:"AcceptLanguage,omitempty"`
	// Specifies whether to enable auto scaling. This parameter is required. A value of true indicates that auto scaling is enabled or the policy is updated. A value of false indicates shutdown. After auto scaling is disabled, no automatic release is performed on existing elastic nodes, and they continue to incur charges.
	//
	// example:
	//
	// true
	Elastic *bool `json:"Elastic,omitempty" xml:"Elastic,omitempty"`
	// The scaling method. This parameter is required when auto scaling is enabled. CronHPA indicates time-based scaling, and AutoHPA indicates load-based scaling.
	//
	// example:
	//
	// CronHPA
	ElasticType *string `json:"ElasticType,omitempty" xml:"ElasticType,omitempty"`
	// The time periods during which automatic scale-in is allowed daily. This parameter is required when you use AutoHPA. You can configure 1 to 3 non-overlapping time periods, which cannot cover the entire day. Automatic scale-out is still allowed outside these time periods.
	EnableScaleTimePolicyListShrink *string `json:"EnableScaleTimePolicyList,omitempty" xml:"EnableScaleTimePolicyList,omitempty"`
	// The unique ID of the target gateway. This parameter is required. You can view the ID in the cloud-native gateway list in the MSE console.
	//
	// example:
	//
	// gw-1a2b3c4d5e6f****
	GatewayUniqueId *string `json:"GatewayUniqueId,omitempty" xml:"GatewayUniqueId,omitempty"`
	// Specifies the load watermark for scaling when you use AutoHPA. A value of true indicates that the warning watermark is used. A value of false indicates that the safe watermark is used.
	//
	// example:
	//
	// false
	LoadWarningThreshold *bool `json:"LoadWarningThreshold,omitempty" xml:"LoadWarningThreshold,omitempty"`
	// The maximum total number of nodes for the gateway when scaling based on load watermarks, including fixed nodes. This parameter is required when you use AutoHPA. The value must be greater than the number of fixed nodes. The default upper limit is twice the number of fixed nodes.
	//
	// example:
	//
	// 20
	MaxReplica *int32 `json:"MaxReplica,omitempty" xml:"MaxReplica,omitempty"`
	// The scheduled scaling policy executed daily based on UTC+8. This parameter is required when you use CronHPA. You can configure Settings for 1 to 3 time periods. Each period must be at least 2 hours long and can span across days. Time periods cannot overlap, and the start and end times cannot be duplicated. Commit the complete list of time periods when you update the policy.
	TimePolicyListShrink *string `json:"TimePolicyList,omitempty" xml:"TimePolicyList,omitempty"`
}

func (s UpdateGatewayElasticPolicyShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayElasticPolicyShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) GetAcceptLanguage() *string {
	return s.AcceptLanguage
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) GetElastic() *bool {
	return s.Elastic
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) GetElasticType() *string {
	return s.ElasticType
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) GetEnableScaleTimePolicyListShrink() *string {
	return s.EnableScaleTimePolicyListShrink
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) GetGatewayUniqueId() *string {
	return s.GatewayUniqueId
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) GetLoadWarningThreshold() *bool {
	return s.LoadWarningThreshold
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) GetMaxReplica() *int32 {
	return s.MaxReplica
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) GetTimePolicyListShrink() *string {
	return s.TimePolicyListShrink
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) SetAcceptLanguage(v string) *UpdateGatewayElasticPolicyShrinkRequest {
	s.AcceptLanguage = &v
	return s
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) SetElastic(v bool) *UpdateGatewayElasticPolicyShrinkRequest {
	s.Elastic = &v
	return s
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) SetElasticType(v string) *UpdateGatewayElasticPolicyShrinkRequest {
	s.ElasticType = &v
	return s
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) SetEnableScaleTimePolicyListShrink(v string) *UpdateGatewayElasticPolicyShrinkRequest {
	s.EnableScaleTimePolicyListShrink = &v
	return s
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) SetGatewayUniqueId(v string) *UpdateGatewayElasticPolicyShrinkRequest {
	s.GatewayUniqueId = &v
	return s
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) SetLoadWarningThreshold(v bool) *UpdateGatewayElasticPolicyShrinkRequest {
	s.LoadWarningThreshold = &v
	return s
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) SetMaxReplica(v int32) *UpdateGatewayElasticPolicyShrinkRequest {
	s.MaxReplica = &v
	return s
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) SetTimePolicyListShrink(v string) *UpdateGatewayElasticPolicyShrinkRequest {
	s.TimePolicyListShrink = &v
	return s
}

func (s *UpdateGatewayElasticPolicyShrinkRequest) Validate() error {
	return dara.Validate(s)
}
