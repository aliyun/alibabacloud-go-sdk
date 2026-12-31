// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGatewayElasticPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptLanguage(v string) *UpdateGatewayElasticPolicyRequest
	GetAcceptLanguage() *string
	SetElastic(v bool) *UpdateGatewayElasticPolicyRequest
	GetElastic() *bool
	SetElasticType(v string) *UpdateGatewayElasticPolicyRequest
	GetElasticType() *string
	SetEnableScaleTimePolicyList(v []*UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList) *UpdateGatewayElasticPolicyRequest
	GetEnableScaleTimePolicyList() []*UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList
	SetGatewayUniqueId(v string) *UpdateGatewayElasticPolicyRequest
	GetGatewayUniqueId() *string
	SetLoadWarningThreshold(v bool) *UpdateGatewayElasticPolicyRequest
	GetLoadWarningThreshold() *bool
	SetMaxReplica(v int32) *UpdateGatewayElasticPolicyRequest
	GetMaxReplica() *int32
	SetTimePolicyList(v []*UpdateGatewayElasticPolicyRequestTimePolicyList) *UpdateGatewayElasticPolicyRequest
	GetTimePolicyList() []*UpdateGatewayElasticPolicyRequestTimePolicyList
}

type UpdateGatewayElasticPolicyRequest struct {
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
	EnableScaleTimePolicyList []*UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList `json:"EnableScaleTimePolicyList,omitempty" xml:"EnableScaleTimePolicyList,omitempty" type:"Repeated"`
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
	TimePolicyList []*UpdateGatewayElasticPolicyRequestTimePolicyList `json:"TimePolicyList,omitempty" xml:"TimePolicyList,omitempty" type:"Repeated"`
}

func (s UpdateGatewayElasticPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayElasticPolicyRequest) GoString() string {
	return s.String()
}

func (s *UpdateGatewayElasticPolicyRequest) GetAcceptLanguage() *string {
	return s.AcceptLanguage
}

func (s *UpdateGatewayElasticPolicyRequest) GetElastic() *bool {
	return s.Elastic
}

func (s *UpdateGatewayElasticPolicyRequest) GetElasticType() *string {
	return s.ElasticType
}

func (s *UpdateGatewayElasticPolicyRequest) GetEnableScaleTimePolicyList() []*UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList {
	return s.EnableScaleTimePolicyList
}

func (s *UpdateGatewayElasticPolicyRequest) GetGatewayUniqueId() *string {
	return s.GatewayUniqueId
}

func (s *UpdateGatewayElasticPolicyRequest) GetLoadWarningThreshold() *bool {
	return s.LoadWarningThreshold
}

func (s *UpdateGatewayElasticPolicyRequest) GetMaxReplica() *int32 {
	return s.MaxReplica
}

func (s *UpdateGatewayElasticPolicyRequest) GetTimePolicyList() []*UpdateGatewayElasticPolicyRequestTimePolicyList {
	return s.TimePolicyList
}

func (s *UpdateGatewayElasticPolicyRequest) SetAcceptLanguage(v string) *UpdateGatewayElasticPolicyRequest {
	s.AcceptLanguage = &v
	return s
}

func (s *UpdateGatewayElasticPolicyRequest) SetElastic(v bool) *UpdateGatewayElasticPolicyRequest {
	s.Elastic = &v
	return s
}

func (s *UpdateGatewayElasticPolicyRequest) SetElasticType(v string) *UpdateGatewayElasticPolicyRequest {
	s.ElasticType = &v
	return s
}

func (s *UpdateGatewayElasticPolicyRequest) SetEnableScaleTimePolicyList(v []*UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList) *UpdateGatewayElasticPolicyRequest {
	s.EnableScaleTimePolicyList = v
	return s
}

func (s *UpdateGatewayElasticPolicyRequest) SetGatewayUniqueId(v string) *UpdateGatewayElasticPolicyRequest {
	s.GatewayUniqueId = &v
	return s
}

func (s *UpdateGatewayElasticPolicyRequest) SetLoadWarningThreshold(v bool) *UpdateGatewayElasticPolicyRequest {
	s.LoadWarningThreshold = &v
	return s
}

func (s *UpdateGatewayElasticPolicyRequest) SetMaxReplica(v int32) *UpdateGatewayElasticPolicyRequest {
	s.MaxReplica = &v
	return s
}

func (s *UpdateGatewayElasticPolicyRequest) SetTimePolicyList(v []*UpdateGatewayElasticPolicyRequestTimePolicyList) *UpdateGatewayElasticPolicyRequest {
	s.TimePolicyList = v
	return s
}

func (s *UpdateGatewayElasticPolicyRequest) Validate() error {
	if s.EnableScaleTimePolicyList != nil {
		for _, item := range s.EnableScaleTimePolicyList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TimePolicyList != nil {
		for _, item := range s.TimePolicyList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList struct {
	// The end time for allowed automatic scale-in, based on UTC+8. The format is HH:mm in the 24-hour clock system. If the end time is earlier than the start time, it indicates that the period ends on the next day.
	//
	// example:
	//
	// 06:00
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The start time for allowed automatic scale-in, based on UTC+8. The format is HH:mm in the 24-hour clock system.
	//
	// example:
	//
	// 01:00
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList) GoString() string {
	return s.String()
}

func (s *UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList) GetEndTime() *string {
	return s.EndTime
}

func (s *UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList) GetStartTime() *string {
	return s.StartTime
}

func (s *UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList) SetEndTime(v string) *UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList {
	s.EndTime = &v
	return s
}

func (s *UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList) SetStartTime(v string) *UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList {
	s.StartTime = &v
	return s
}

func (s *UpdateGatewayElasticPolicyRequestEnableScaleTimePolicyList) Validate() error {
	return dara.Validate(s)
}

type UpdateGatewayElasticPolicyRequestTimePolicyList struct {
	// The target total number of nodes for the gateway during the time period, including fixed nodes. The value must be greater than the number of fixed nodes. The default upper limit is twice the number of fixed nodes. For example, if the gateway has 10 fixed nodes, setting this parameter to 20 indicates that 10 elastic nodes are added.
	//
	// example:
	//
	// 20
	DesiredReplica *int32 `json:"DesiredReplica,omitempty" xml:"DesiredReplica,omitempty"`
	// The end time for scheduled scale-out, based on UTC+8. The format is HH:mm in the 24-hour clock system. If the end time is earlier than the start time, it indicates that the period ends on the next day. After the time period ends, the gateway is scaled in to the fixed number of nodes.
	//
	// example:
	//
	// 14:00
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The start time for scheduled scale-out, based on UTC+8. The format is HH:mm in the 24-hour clock system.
	//
	// example:
	//
	// 11:00
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s UpdateGatewayElasticPolicyRequestTimePolicyList) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayElasticPolicyRequestTimePolicyList) GoString() string {
	return s.String()
}

func (s *UpdateGatewayElasticPolicyRequestTimePolicyList) GetDesiredReplica() *int32 {
	return s.DesiredReplica
}

func (s *UpdateGatewayElasticPolicyRequestTimePolicyList) GetEndTime() *string {
	return s.EndTime
}

func (s *UpdateGatewayElasticPolicyRequestTimePolicyList) GetStartTime() *string {
	return s.StartTime
}

func (s *UpdateGatewayElasticPolicyRequestTimePolicyList) SetDesiredReplica(v int32) *UpdateGatewayElasticPolicyRequestTimePolicyList {
	s.DesiredReplica = &v
	return s
}

func (s *UpdateGatewayElasticPolicyRequestTimePolicyList) SetEndTime(v string) *UpdateGatewayElasticPolicyRequestTimePolicyList {
	s.EndTime = &v
	return s
}

func (s *UpdateGatewayElasticPolicyRequestTimePolicyList) SetStartTime(v string) *UpdateGatewayElasticPolicyRequestTimePolicyList {
	s.StartTime = &v
	return s
}

func (s *UpdateGatewayElasticPolicyRequestTimePolicyList) Validate() error {
	return dara.Validate(s)
}
