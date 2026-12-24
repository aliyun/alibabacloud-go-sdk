// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPrometheusMetricsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliyunLang(v string) *ListPrometheusMetricsRequest
	GetAliyunLang() *string
	SetEndTime(v int32) *ListPrometheusMetricsRequest
	GetEndTime() *int32
	SetMaxResults(v int32) *ListPrometheusMetricsRequest
	GetMaxResults() *int32
	SetResourceGroupId(v string) *ListPrometheusMetricsRequest
	GetResourceGroupId() *string
	SetStartTime(v int32) *ListPrometheusMetricsRequest
	GetStartTime() *int32
}

type ListPrometheusMetricsRequest struct {
	// The language. Default value: zh. Valid values: zh, en.
	//
	// example:
	//
	// zh
	AliyunLang *string `json:"aliyunLang,omitempty" xml:"aliyunLang,omitempty"`
	// The end time, in seconds. Default value: the current time. Limit: endTime - startTime <= 10 minutes.
	//
	// example:
	//
	// 1737685396
	EndTime *int32 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The maximum number of records to return. Maximum value: 3000.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// rg-acfm3gn5i6bigbi
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The start time, in seconds. Default value: 10 minutes before the end time.
	//
	// example:
	//
	// 1737685096
	StartTime *int32 `json:"startTime,omitempty" xml:"startTime,omitempty"`
}

func (s ListPrometheusMetricsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPrometheusMetricsRequest) GoString() string {
	return s.String()
}

func (s *ListPrometheusMetricsRequest) GetAliyunLang() *string {
	return s.AliyunLang
}

func (s *ListPrometheusMetricsRequest) GetEndTime() *int32 {
	return s.EndTime
}

func (s *ListPrometheusMetricsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPrometheusMetricsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListPrometheusMetricsRequest) GetStartTime() *int32 {
	return s.StartTime
}

func (s *ListPrometheusMetricsRequest) SetAliyunLang(v string) *ListPrometheusMetricsRequest {
	s.AliyunLang = &v
	return s
}

func (s *ListPrometheusMetricsRequest) SetEndTime(v int32) *ListPrometheusMetricsRequest {
	s.EndTime = &v
	return s
}

func (s *ListPrometheusMetricsRequest) SetMaxResults(v int32) *ListPrometheusMetricsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListPrometheusMetricsRequest) SetResourceGroupId(v string) *ListPrometheusMetricsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListPrometheusMetricsRequest) SetStartTime(v int32) *ListPrometheusMetricsRequest {
	s.StartTime = &v
	return s
}

func (s *ListPrometheusMetricsRequest) Validate() error {
	return dara.Validate(s)
}
