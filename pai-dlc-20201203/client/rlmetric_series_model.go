// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLMetricSeries interface {
	dara.Model
	String() string
	GoString() string
	SetAggregation(v string) *RLMetricSeries
	GetAggregation() *string
	SetDownsampled(v bool) *RLMetricSeries
	GetDownsampled() *bool
	SetMetricName(v string) *RLMetricSeries
	GetMetricName() *string
	SetPoints(v []*RLMetricPoint) *RLMetricSeries
	GetPoints() []*RLMetricPoint
}

type RLMetricSeries struct {
	// The effective aggregation policy, returned even if no downsampling is applied.
	//
	// example:
	//
	// Last
	Aggregation *string `json:"Aggregation,omitempty" xml:"Aggregation,omitempty"`
	// Specifies whether equal-width step bucketing is applied to meet the maximum number of points.
	//
	// example:
	//
	// false
	Downsampled *bool `json:"Downsampled,omitempty" xml:"Downsampled,omitempty"`
	// The exact metric key for the current query.
	//
	// example:
	//
	// actor/ppo_kl
	MetricName *string `json:"MetricName,omitempty" xml:"MetricName,omitempty"`
	// The finite data points or aggregation buckets sorted by step in ascending order. For the same step, the latest source event is used. Returns [] instead of null when no finite points are available.
	//
	// example:
	//
	// [{"Step":1,"GmtTime":"2026-09-10T06:00:00Z","Value":0.012}]
	Points []*RLMetricPoint `json:"Points,omitempty" xml:"Points,omitempty" type:"Repeated"`
}

func (s RLMetricSeries) String() string {
	return dara.Prettify(s)
}

func (s RLMetricSeries) GoString() string {
	return s.String()
}

func (s *RLMetricSeries) GetAggregation() *string {
	return s.Aggregation
}

func (s *RLMetricSeries) GetDownsampled() *bool {
	return s.Downsampled
}

func (s *RLMetricSeries) GetMetricName() *string {
	return s.MetricName
}

func (s *RLMetricSeries) GetPoints() []*RLMetricPoint {
	return s.Points
}

func (s *RLMetricSeries) SetAggregation(v string) *RLMetricSeries {
	s.Aggregation = &v
	return s
}

func (s *RLMetricSeries) SetDownsampled(v bool) *RLMetricSeries {
	s.Downsampled = &v
	return s
}

func (s *RLMetricSeries) SetMetricName(v string) *RLMetricSeries {
	s.MetricName = &v
	return s
}

func (s *RLMetricSeries) SetPoints(v []*RLMetricPoint) *RLMetricSeries {
	s.Points = v
	return s
}

func (s *RLMetricSeries) Validate() error {
	if s.Points != nil {
		for _, item := range s.Points {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
