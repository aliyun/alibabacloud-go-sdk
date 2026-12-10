// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMetricMetaListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeMetricMetaListResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeMetricMetaListResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeMetricMetaListResponseBody
	GetRequestId() *string
	SetResources(v *DescribeMetricMetaListResponseBodyResources) *DescribeMetricMetaListResponseBody
	GetResources() *DescribeMetricMetaListResponseBodyResources
	SetSuccess(v bool) *DescribeMetricMetaListResponseBody
	GetSuccess() *bool
	SetTotalCount(v string) *DescribeMetricMetaListResponseBody
	GetTotalCount() *string
}

type DescribeMetricMetaListResponseBody struct {
	// The status code.
	//
	// > A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// The Request is not authorization.
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// CDE9EAFF-D54E-4024-BBFC-B0AAC883143B
	RequestId *string                                      `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Resources *DescribeMetricMetaListResponseBodyResources `json:"Resources,omitempty" xml:"Resources,omitempty" type:"Struct"`
	// Indicates whether the operation was successful. Valid values:
	//
	// - true: The operation was successful.
	//
	// - false: The operation failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 10
	TotalCount *string `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeMetricMetaListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricMetaListResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeMetricMetaListResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeMetricMetaListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeMetricMetaListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeMetricMetaListResponseBody) GetResources() *DescribeMetricMetaListResponseBodyResources {
	return s.Resources
}

func (s *DescribeMetricMetaListResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeMetricMetaListResponseBody) GetTotalCount() *string {
	return s.TotalCount
}

func (s *DescribeMetricMetaListResponseBody) SetCode(v string) *DescribeMetricMetaListResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeMetricMetaListResponseBody) SetMessage(v string) *DescribeMetricMetaListResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeMetricMetaListResponseBody) SetRequestId(v string) *DescribeMetricMetaListResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeMetricMetaListResponseBody) SetResources(v *DescribeMetricMetaListResponseBodyResources) *DescribeMetricMetaListResponseBody {
	s.Resources = v
	return s
}

func (s *DescribeMetricMetaListResponseBody) SetSuccess(v bool) *DescribeMetricMetaListResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeMetricMetaListResponseBody) SetTotalCount(v string) *DescribeMetricMetaListResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeMetricMetaListResponseBody) Validate() error {
	if s.Resources != nil {
		if err := s.Resources.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeMetricMetaListResponseBodyResources struct {
	Resource []*DescribeMetricMetaListResponseBodyResourcesResource `json:"Resource,omitempty" xml:"Resource,omitempty" type:"Repeated"`
}

func (s DescribeMetricMetaListResponseBodyResources) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricMetaListResponseBodyResources) GoString() string {
	return s.String()
}

func (s *DescribeMetricMetaListResponseBodyResources) GetResource() []*DescribeMetricMetaListResponseBodyResourcesResource {
	return s.Resource
}

func (s *DescribeMetricMetaListResponseBodyResources) SetResource(v []*DescribeMetricMetaListResponseBodyResourcesResource) *DescribeMetricMetaListResponseBodyResources {
	s.Resource = v
	return s
}

func (s *DescribeMetricMetaListResponseBodyResources) Validate() error {
	if s.Resource != nil {
		for _, item := range s.Resource {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeMetricMetaListResponseBodyResourcesResource struct {
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	Dimensions  *string `json:"Dimensions,omitempty" xml:"Dimensions,omitempty"`
	Labels      *string `json:"Labels,omitempty" xml:"Labels,omitempty"`
	MetricName  *string `json:"MetricName,omitempty" xml:"MetricName,omitempty"`
	Namespace   *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	Periods     *string `json:"Periods,omitempty" xml:"Periods,omitempty"`
	Statistics  *string `json:"Statistics,omitempty" xml:"Statistics,omitempty"`
	Unit        *string `json:"Unit,omitempty" xml:"Unit,omitempty"`
}

func (s DescribeMetricMetaListResponseBodyResourcesResource) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricMetaListResponseBodyResourcesResource) GoString() string {
	return s.String()
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) GetDescription() *string {
	return s.Description
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) GetDimensions() *string {
	return s.Dimensions
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) GetLabels() *string {
	return s.Labels
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) GetMetricName() *string {
	return s.MetricName
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) GetNamespace() *string {
	return s.Namespace
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) GetPeriods() *string {
	return s.Periods
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) GetStatistics() *string {
	return s.Statistics
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) GetUnit() *string {
	return s.Unit
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) SetDescription(v string) *DescribeMetricMetaListResponseBodyResourcesResource {
	s.Description = &v
	return s
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) SetDimensions(v string) *DescribeMetricMetaListResponseBodyResourcesResource {
	s.Dimensions = &v
	return s
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) SetLabels(v string) *DescribeMetricMetaListResponseBodyResourcesResource {
	s.Labels = &v
	return s
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) SetMetricName(v string) *DescribeMetricMetaListResponseBodyResourcesResource {
	s.MetricName = &v
	return s
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) SetNamespace(v string) *DescribeMetricMetaListResponseBodyResourcesResource {
	s.Namespace = &v
	return s
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) SetPeriods(v string) *DescribeMetricMetaListResponseBodyResourcesResource {
	s.Periods = &v
	return s
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) SetStatistics(v string) *DescribeMetricMetaListResponseBodyResourcesResource {
	s.Statistics = &v
	return s
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) SetUnit(v string) *DescribeMetricMetaListResponseBodyResourcesResource {
	s.Unit = &v
	return s
}

func (s *DescribeMetricMetaListResponseBodyResourcesResource) Validate() error {
	return dara.Validate(s)
}
