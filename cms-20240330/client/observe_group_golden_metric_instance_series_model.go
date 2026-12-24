// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iObserveGroupGoldenMetricInstanceSeries interface {
	dara.Model
	String() string
	GoString() string
	SetKey(v string) *ObserveGroupGoldenMetricInstanceSeries
	GetKey() *string
	SetPoints(v []*ObserveGroupGoldenMetricInstancePoint) *ObserveGroupGoldenMetricInstanceSeries
	GetPoints() []*ObserveGroupGoldenMetricInstancePoint
	SetRegion(v string) *ObserveGroupGoldenMetricInstanceSeries
	GetRegion() *string
}

type ObserveGroupGoldenMetricInstanceSeries struct {
	// 实体键。
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// 实例指标样本。
	Points []*ObserveGroupGoldenMetricInstancePoint `json:"points,omitempty" xml:"points,omitempty" type:"Repeated"`
	// 资源地域。
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
}

func (s ObserveGroupGoldenMetricInstanceSeries) String() string {
	return dara.Prettify(s)
}

func (s ObserveGroupGoldenMetricInstanceSeries) GoString() string {
	return s.String()
}

func (s *ObserveGroupGoldenMetricInstanceSeries) GetKey() *string {
	return s.Key
}

func (s *ObserveGroupGoldenMetricInstanceSeries) GetPoints() []*ObserveGroupGoldenMetricInstancePoint {
	return s.Points
}

func (s *ObserveGroupGoldenMetricInstanceSeries) GetRegion() *string {
	return s.Region
}

func (s *ObserveGroupGoldenMetricInstanceSeries) SetKey(v string) *ObserveGroupGoldenMetricInstanceSeries {
	s.Key = &v
	return s
}

func (s *ObserveGroupGoldenMetricInstanceSeries) SetPoints(v []*ObserveGroupGoldenMetricInstancePoint) *ObserveGroupGoldenMetricInstanceSeries {
	s.Points = v
	return s
}

func (s *ObserveGroupGoldenMetricInstanceSeries) SetRegion(v string) *ObserveGroupGoldenMetricInstanceSeries {
	s.Region = &v
	return s
}

func (s *ObserveGroupGoldenMetricInstanceSeries) Validate() error {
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
