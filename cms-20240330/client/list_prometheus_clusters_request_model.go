// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPrometheusClustersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListPrometheusClustersRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListPrometheusClustersRequest
	GetNextToken() *string
	SetPrometheusClusterName(v string) *ListPrometheusClustersRequest
	GetPrometheusClusterName() *string
	SetResourceGroupId(v string) *ListPrometheusClustersRequest
	GetResourceGroupId() *string
	SetTag(v []*ListPrometheusClustersRequestTag) *ListPrometheusClustersRequest
	GetTag() []*ListPrometheusClustersRequestTag
}

type ListPrometheusClustersRequest struct {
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
	Tag []*ListPrometheusClustersRequestTag `json:"tag,omitempty" xml:"tag,omitempty" type:"Repeated"`
}

func (s ListPrometheusClustersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPrometheusClustersRequest) GoString() string {
	return s.String()
}

func (s *ListPrometheusClustersRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPrometheusClustersRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListPrometheusClustersRequest) GetPrometheusClusterName() *string {
	return s.PrometheusClusterName
}

func (s *ListPrometheusClustersRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListPrometheusClustersRequest) GetTag() []*ListPrometheusClustersRequestTag {
	return s.Tag
}

func (s *ListPrometheusClustersRequest) SetMaxResults(v int32) *ListPrometheusClustersRequest {
	s.MaxResults = &v
	return s
}

func (s *ListPrometheusClustersRequest) SetNextToken(v string) *ListPrometheusClustersRequest {
	s.NextToken = &v
	return s
}

func (s *ListPrometheusClustersRequest) SetPrometheusClusterName(v string) *ListPrometheusClustersRequest {
	s.PrometheusClusterName = &v
	return s
}

func (s *ListPrometheusClustersRequest) SetResourceGroupId(v string) *ListPrometheusClustersRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListPrometheusClustersRequest) SetTag(v []*ListPrometheusClustersRequestTag) *ListPrometheusClustersRequest {
	s.Tag = v
	return s
}

func (s *ListPrometheusClustersRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPrometheusClustersRequestTag struct {
	// The tag key.
	//
	// example:
	//
	// key1
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// value1
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ListPrometheusClustersRequestTag) String() string {
	return dara.Prettify(s)
}

func (s ListPrometheusClustersRequestTag) GoString() string {
	return s.String()
}

func (s *ListPrometheusClustersRequestTag) GetKey() *string {
	return s.Key
}

func (s *ListPrometheusClustersRequestTag) GetValue() *string {
	return s.Value
}

func (s *ListPrometheusClustersRequestTag) SetKey(v string) *ListPrometheusClustersRequestTag {
	s.Key = &v
	return s
}

func (s *ListPrometheusClustersRequestTag) SetValue(v string) *ListPrometheusClustersRequestTag {
	s.Value = &v
	return s
}

func (s *ListPrometheusClustersRequestTag) Validate() error {
	return dara.Validate(s)
}
