// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAddonMetricsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGroups(v []*GetAddonMetricsResponseBodyGroups) *GetAddonMetricsResponseBody
	GetGroups() []*GetAddonMetricsResponseBodyGroups
	SetRequestId(v string) *GetAddonMetricsResponseBody
	GetRequestId() *string
}

type GetAddonMetricsResponseBody struct {
	// The list of metric groups for the add-on.
	Groups []*GetAddonMetricsResponseBodyGroups `json:"groups,omitempty" xml:"groups,omitempty" type:"Repeated"`
	// Id of the request
	//
	// example:
	//
	// 264C3E89-XXXX-XXXX-XXXX-CE9C2196C7DC
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAddonMetricsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAddonMetricsResponseBody) GoString() string {
	return s.String()
}

func (s *GetAddonMetricsResponseBody) GetGroups() []*GetAddonMetricsResponseBodyGroups {
	return s.Groups
}

func (s *GetAddonMetricsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAddonMetricsResponseBody) SetGroups(v []*GetAddonMetricsResponseBodyGroups) *GetAddonMetricsResponseBody {
	s.Groups = v
	return s
}

func (s *GetAddonMetricsResponseBody) SetRequestId(v string) *GetAddonMetricsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAddonMetricsResponseBody) Validate() error {
	if s.Groups != nil {
		for _, item := range s.Groups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAddonMetricsResponseBodyGroups struct {
	// The name of the metric group.
	//
	// example:
	//
	// app_overview
	Group *string `json:"group,omitempty" xml:"group,omitempty"`
	// The list of label definitions for the metric group.
	Labels []*GetAddonMetricsResponseBodyGroupsLabels `json:"labels,omitempty" xml:"labels,omitempty" type:"Repeated"`
	// The list of metrics in the group.
	Metrics []*GetAddonMetricsResponseBodyGroupsMetrics `json:"metrics,omitempty" xml:"metrics,omitempty" type:"Repeated"`
}

func (s GetAddonMetricsResponseBodyGroups) String() string {
	return dara.Prettify(s)
}

func (s GetAddonMetricsResponseBodyGroups) GoString() string {
	return s.String()
}

func (s *GetAddonMetricsResponseBodyGroups) GetGroup() *string {
	return s.Group
}

func (s *GetAddonMetricsResponseBodyGroups) GetLabels() []*GetAddonMetricsResponseBodyGroupsLabels {
	return s.Labels
}

func (s *GetAddonMetricsResponseBodyGroups) GetMetrics() []*GetAddonMetricsResponseBodyGroupsMetrics {
	return s.Metrics
}

func (s *GetAddonMetricsResponseBodyGroups) SetGroup(v string) *GetAddonMetricsResponseBodyGroups {
	s.Group = &v
	return s
}

func (s *GetAddonMetricsResponseBodyGroups) SetLabels(v []*GetAddonMetricsResponseBodyGroupsLabels) *GetAddonMetricsResponseBodyGroups {
	s.Labels = v
	return s
}

func (s *GetAddonMetricsResponseBodyGroups) SetMetrics(v []*GetAddonMetricsResponseBodyGroupsMetrics) *GetAddonMetricsResponseBodyGroups {
	s.Metrics = v
	return s
}

func (s *GetAddonMetricsResponseBodyGroups) Validate() error {
	if s.Labels != nil {
		for _, item := range s.Labels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Metrics != nil {
		for _, item := range s.Metrics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAddonMetricsResponseBodyGroupsLabels struct {
	// The description of the group label.
	//
	// example:
	//
	// Application ID
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The key of the group label.
	//
	// example:
	//
	// appId
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The source identifier of the group label. This field is returned when the source value is not empty and is omitted when the value is empty.
	//
	// example:
	//
	// console
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s GetAddonMetricsResponseBodyGroupsLabels) String() string {
	return dara.Prettify(s)
}

func (s GetAddonMetricsResponseBodyGroupsLabels) GoString() string {
	return s.String()
}

func (s *GetAddonMetricsResponseBodyGroupsLabels) GetDescription() *string {
	return s.Description
}

func (s *GetAddonMetricsResponseBodyGroupsLabels) GetKey() *string {
	return s.Key
}

func (s *GetAddonMetricsResponseBodyGroupsLabels) GetSource() *string {
	return s.Source
}

func (s *GetAddonMetricsResponseBodyGroupsLabels) SetDescription(v string) *GetAddonMetricsResponseBodyGroupsLabels {
	s.Description = &v
	return s
}

func (s *GetAddonMetricsResponseBodyGroupsLabels) SetKey(v string) *GetAddonMetricsResponseBodyGroupsLabels {
	s.Key = &v
	return s
}

func (s *GetAddonMetricsResponseBodyGroupsLabels) SetSource(v string) *GetAddonMetricsResponseBodyGroupsLabels {
	s.Source = &v
	return s
}

func (s *GetAddonMetricsResponseBodyGroupsLabels) Validate() error {
	return dara.Validate(s)
}

type GetAddonMetricsResponseBodyGroupsMetrics struct {
	// The description.
	//
	// example:
	//
	// Task execution duration
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The list of label definitions for the metric.
	Labels []*GetAddonMetricsResponseBodyGroupsMetricsLabels `json:"labels,omitempty" xml:"labels,omitempty" type:"Repeated"`
	// The name of the metric.
	//
	// example:
	//
	// job_cost_time
	Metric *string `json:"metric,omitempty" xml:"metric,omitempty"`
	// The metric type, such as `Counter` or `Gauge`.
	//
	// example:
	//
	// Gauge
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The unit.
	//
	// example:
	//
	// s
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
}

func (s GetAddonMetricsResponseBodyGroupsMetrics) String() string {
	return dara.Prettify(s)
}

func (s GetAddonMetricsResponseBodyGroupsMetrics) GoString() string {
	return s.String()
}

func (s *GetAddonMetricsResponseBodyGroupsMetrics) GetDescription() *string {
	return s.Description
}

func (s *GetAddonMetricsResponseBodyGroupsMetrics) GetLabels() []*GetAddonMetricsResponseBodyGroupsMetricsLabels {
	return s.Labels
}

func (s *GetAddonMetricsResponseBodyGroupsMetrics) GetMetric() *string {
	return s.Metric
}

func (s *GetAddonMetricsResponseBodyGroupsMetrics) GetType() *string {
	return s.Type
}

func (s *GetAddonMetricsResponseBodyGroupsMetrics) GetUnit() *string {
	return s.Unit
}

func (s *GetAddonMetricsResponseBodyGroupsMetrics) SetDescription(v string) *GetAddonMetricsResponseBodyGroupsMetrics {
	s.Description = &v
	return s
}

func (s *GetAddonMetricsResponseBodyGroupsMetrics) SetLabels(v []*GetAddonMetricsResponseBodyGroupsMetricsLabels) *GetAddonMetricsResponseBodyGroupsMetrics {
	s.Labels = v
	return s
}

func (s *GetAddonMetricsResponseBodyGroupsMetrics) SetMetric(v string) *GetAddonMetricsResponseBodyGroupsMetrics {
	s.Metric = &v
	return s
}

func (s *GetAddonMetricsResponseBodyGroupsMetrics) SetType(v string) *GetAddonMetricsResponseBodyGroupsMetrics {
	s.Type = &v
	return s
}

func (s *GetAddonMetricsResponseBodyGroupsMetrics) SetUnit(v string) *GetAddonMetricsResponseBodyGroupsMetrics {
	s.Unit = &v
	return s
}

func (s *GetAddonMetricsResponseBodyGroupsMetrics) Validate() error {
	if s.Labels != nil {
		for _, item := range s.Labels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAddonMetricsResponseBodyGroupsMetricsLabels struct {
	// The description.
	//
	// example:
	//
	// Application ID
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The key of the metric label.
	//
	// example:
	//
	// appId
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The business source.
	//
	// example:
	//
	// user
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s GetAddonMetricsResponseBodyGroupsMetricsLabels) String() string {
	return dara.Prettify(s)
}

func (s GetAddonMetricsResponseBodyGroupsMetricsLabels) GoString() string {
	return s.String()
}

func (s *GetAddonMetricsResponseBodyGroupsMetricsLabels) GetDescription() *string {
	return s.Description
}

func (s *GetAddonMetricsResponseBodyGroupsMetricsLabels) GetKey() *string {
	return s.Key
}

func (s *GetAddonMetricsResponseBodyGroupsMetricsLabels) GetSource() *string {
	return s.Source
}

func (s *GetAddonMetricsResponseBodyGroupsMetricsLabels) SetDescription(v string) *GetAddonMetricsResponseBodyGroupsMetricsLabels {
	s.Description = &v
	return s
}

func (s *GetAddonMetricsResponseBodyGroupsMetricsLabels) SetKey(v string) *GetAddonMetricsResponseBodyGroupsMetricsLabels {
	s.Key = &v
	return s
}

func (s *GetAddonMetricsResponseBodyGroupsMetricsLabels) SetSource(v string) *GetAddonMetricsResponseBodyGroupsMetricsLabels {
	s.Source = &v
	return s
}

func (s *GetAddonMetricsResponseBodyGroupsMetricsLabels) Validate() error {
	return dara.Validate(s)
}
