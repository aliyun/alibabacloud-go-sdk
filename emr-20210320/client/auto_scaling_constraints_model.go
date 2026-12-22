// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAutoScalingConstraints interface {
	dara.Model
	String() string
	GoString() string
	SetAutoScalingMetricUnits(v []*MetricUnitValue) *AutoScalingConstraints
	GetAutoScalingMetricUnits() []*MetricUnitValue
	SetDefaultMetricTriggeredRules(v []*ScalingRule) *AutoScalingConstraints
	GetDefaultMetricTriggeredRules() []*ScalingRule
	SetMaxAdjustmentValue(v int32) *AutoScalingConstraints
	GetMaxAdjustmentValue() *int32
	SetMaxByLoadRuleCount(v int32) *AutoScalingConstraints
	GetMaxByLoadRuleCount() *int32
	SetMaxByTimeRuleCount(v int32) *AutoScalingConstraints
	GetMaxByTimeRuleCount() *int32
	SetSupportMetricTags(v []*AutoScalingConstraintsSupportMetricTags) *AutoScalingConstraints
	GetSupportMetricTags() []*AutoScalingConstraintsSupportMetricTags
	SetSupportMetrics(v []*string) *AutoScalingConstraints
	GetSupportMetrics() []*string
	SetSupportRuleTypes(v []*string) *AutoScalingConstraints
	GetSupportRuleTypes() []*string
}

type AutoScalingConstraints struct {
	// The load-based scaling metric unit descriptions.
	AutoScalingMetricUnits []*MetricUnitValue `json:"AutoScalingMetricUnits,omitempty" xml:"AutoScalingMetricUnits,omitempty" type:"Repeated"`
	// The list of default load-based elastic scaling rules.
	DefaultMetricTriggeredRules []*ScalingRule `json:"DefaultMetricTriggeredRules,omitempty" xml:"DefaultMetricTriggeredRules,omitempty" type:"Repeated"`
	// The maximum number of nodes adjusted per scaling activity.
	//
	// example:
	//
	// 1000
	MaxAdjustmentValue *int32 `json:"MaxAdjustmentValue,omitempty" xml:"MaxAdjustmentValue,omitempty"`
	// The maximum number of load-based rules.
	//
	// example:
	//
	// 10
	MaxByLoadRuleCount *int32 `json:"MaxByLoadRuleCount,omitempty" xml:"MaxByLoadRuleCount,omitempty"`
	// The maximum number of time-based rules.
	//
	// example:
	//
	// 10
	MaxByTimeRuleCount *int32 `json:"MaxByTimeRuleCount,omitempty" xml:"MaxByTimeRuleCount,omitempty"`
	// The list of supported load-based elastic scaling metric tags.
	SupportMetricTags []*AutoScalingConstraintsSupportMetricTags `json:"SupportMetricTags,omitempty" xml:"SupportMetricTags,omitempty" type:"Repeated"`
	// The list of supported load-based elastic scaling metrics.
	//
	// example:
	//
	// ["YarnRootAvailableMemoryUsage","YarnRootAvailableVcores"]
	SupportMetrics []*string `json:"SupportMetrics,omitempty" xml:"SupportMetrics,omitempty" type:"Repeated"`
	// The supported elastic scaling rule types.
	//
	// example:
	//
	// ["TIME_TRIGGER","METRICS_TRIGGER"]
	SupportRuleTypes []*string `json:"SupportRuleTypes,omitempty" xml:"SupportRuleTypes,omitempty" type:"Repeated"`
}

func (s AutoScalingConstraints) String() string {
	return dara.Prettify(s)
}

func (s AutoScalingConstraints) GoString() string {
	return s.String()
}

func (s *AutoScalingConstraints) GetAutoScalingMetricUnits() []*MetricUnitValue {
	return s.AutoScalingMetricUnits
}

func (s *AutoScalingConstraints) GetDefaultMetricTriggeredRules() []*ScalingRule {
	return s.DefaultMetricTriggeredRules
}

func (s *AutoScalingConstraints) GetMaxAdjustmentValue() *int32 {
	return s.MaxAdjustmentValue
}

func (s *AutoScalingConstraints) GetMaxByLoadRuleCount() *int32 {
	return s.MaxByLoadRuleCount
}

func (s *AutoScalingConstraints) GetMaxByTimeRuleCount() *int32 {
	return s.MaxByTimeRuleCount
}

func (s *AutoScalingConstraints) GetSupportMetricTags() []*AutoScalingConstraintsSupportMetricTags {
	return s.SupportMetricTags
}

func (s *AutoScalingConstraints) GetSupportMetrics() []*string {
	return s.SupportMetrics
}

func (s *AutoScalingConstraints) GetSupportRuleTypes() []*string {
	return s.SupportRuleTypes
}

func (s *AutoScalingConstraints) SetAutoScalingMetricUnits(v []*MetricUnitValue) *AutoScalingConstraints {
	s.AutoScalingMetricUnits = v
	return s
}

func (s *AutoScalingConstraints) SetDefaultMetricTriggeredRules(v []*ScalingRule) *AutoScalingConstraints {
	s.DefaultMetricTriggeredRules = v
	return s
}

func (s *AutoScalingConstraints) SetMaxAdjustmentValue(v int32) *AutoScalingConstraints {
	s.MaxAdjustmentValue = &v
	return s
}

func (s *AutoScalingConstraints) SetMaxByLoadRuleCount(v int32) *AutoScalingConstraints {
	s.MaxByLoadRuleCount = &v
	return s
}

func (s *AutoScalingConstraints) SetMaxByTimeRuleCount(v int32) *AutoScalingConstraints {
	s.MaxByTimeRuleCount = &v
	return s
}

func (s *AutoScalingConstraints) SetSupportMetricTags(v []*AutoScalingConstraintsSupportMetricTags) *AutoScalingConstraints {
	s.SupportMetricTags = v
	return s
}

func (s *AutoScalingConstraints) SetSupportMetrics(v []*string) *AutoScalingConstraints {
	s.SupportMetrics = v
	return s
}

func (s *AutoScalingConstraints) SetSupportRuleTypes(v []*string) *AutoScalingConstraints {
	s.SupportRuleTypes = v
	return s
}

func (s *AutoScalingConstraints) Validate() error {
	if s.AutoScalingMetricUnits != nil {
		for _, item := range s.AutoScalingMetricUnits {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DefaultMetricTriggeredRules != nil {
		for _, item := range s.DefaultMetricTriggeredRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SupportMetricTags != nil {
		for _, item := range s.SupportMetricTags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AutoScalingConstraintsSupportMetricTags struct {
	// The metric name.
	//
	// example:
	//
	// YarnRootAvailableMemoryUsage
	MetricName *string `json:"MetricName,omitempty" xml:"MetricName,omitempty"`
	// The metric tag.
	Tags []*Tag `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s AutoScalingConstraintsSupportMetricTags) String() string {
	return dara.Prettify(s)
}

func (s AutoScalingConstraintsSupportMetricTags) GoString() string {
	return s.String()
}

func (s *AutoScalingConstraintsSupportMetricTags) GetMetricName() *string {
	return s.MetricName
}

func (s *AutoScalingConstraintsSupportMetricTags) GetTags() []*Tag {
	return s.Tags
}

func (s *AutoScalingConstraintsSupportMetricTags) SetMetricName(v string) *AutoScalingConstraintsSupportMetricTags {
	s.MetricName = &v
	return s
}

func (s *AutoScalingConstraintsSupportMetricTags) SetTags(v []*Tag) *AutoScalingConstraintsSupportMetricTags {
	s.Tags = v
	return s
}

func (s *AutoScalingConstraintsSupportMetricTags) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
