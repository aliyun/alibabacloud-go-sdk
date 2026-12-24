// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPrometheusClustersShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListPrometheusClustersShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListPrometheusClustersShrinkRequest
	GetNextToken() *string
	SetPrometheusClusterName(v string) *ListPrometheusClustersShrinkRequest
	GetPrometheusClusterName() *string
	SetResourceGroupId(v string) *ListPrometheusClustersShrinkRequest
	GetResourceGroupId() *string
	SetTagShrink(v string) *ListPrometheusClustersShrinkRequest
	GetTagShrink() *string
}

type ListPrometheusClustersShrinkRequest struct {
	// The maximum number of records to return.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The query token.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The name of the instance. Partial matching is supported.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// name1
	PrometheusClusterName *string `json:"prometheusClusterName,omitempty" xml:"prometheusClusterName,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-aek2ynnt6yncany
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The list of tags.
	TagShrink *string `json:"tag,omitempty" xml:"tag,omitempty"`
}

func (s ListPrometheusClustersShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPrometheusClustersShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListPrometheusClustersShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPrometheusClustersShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListPrometheusClustersShrinkRequest) GetPrometheusClusterName() *string {
	return s.PrometheusClusterName
}

func (s *ListPrometheusClustersShrinkRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListPrometheusClustersShrinkRequest) GetTagShrink() *string {
	return s.TagShrink
}

func (s *ListPrometheusClustersShrinkRequest) SetMaxResults(v int32) *ListPrometheusClustersShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListPrometheusClustersShrinkRequest) SetNextToken(v string) *ListPrometheusClustersShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListPrometheusClustersShrinkRequest) SetPrometheusClusterName(v string) *ListPrometheusClustersShrinkRequest {
	s.PrometheusClusterName = &v
	return s
}

func (s *ListPrometheusClustersShrinkRequest) SetResourceGroupId(v string) *ListPrometheusClustersShrinkRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListPrometheusClustersShrinkRequest) SetTagShrink(v string) *ListPrometheusClustersShrinkRequest {
	s.TagShrink = &v
	return s
}

func (s *ListPrometheusClustersShrinkRequest) Validate() error {
	return dara.Validate(s)
}
