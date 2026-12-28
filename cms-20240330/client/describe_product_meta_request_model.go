// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProductMetaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliyunLang(v string) *DescribeProductMetaRequest
	GetAliyunLang() *string
	SetCategory(v string) *DescribeProductMetaRequest
	GetCategory() *string
	SetMaxResults(v int32) *DescribeProductMetaRequest
	GetMaxResults() *int32
	SetNamespace(v string) *DescribeProductMetaRequest
	GetNamespace() *string
	SetNextToken(v string) *DescribeProductMetaRequest
	GetNextToken() *string
	SetProductCode(v string) *DescribeProductMetaRequest
	GetProductCode() *string
}

type DescribeProductMetaRequest struct {
	// The language of the description text for metrics and system events. Set this parameter to zh to prefer Chinese, or set it to en to prefer English.
	//
	// example:
	//
	// zh
	AliyunLang *string `json:"aliyunLang,omitempty" xml:"aliyunLang,omitempty"`
	// The product specification category code of the metric used to filter Alibaba Cloud services. The match is case-insensitive.
	//
	// example:
	//
	// ecs
	Category *string `json:"category,omitempty" xml:"category,omitempty"`
	// The maximum number of products to return per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The metric namespace used to filter Alibaba Cloud services. The match is case-insensitive.
	//
	// example:
	//
	// acs_ecs_dashboard
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The pagination token used to query the next page. Leave this parameter empty for the first query. To query the next page, pass the nextToken value from the previous response as is and keep the filter conditions unchanged. Asterisks in the example indicate masked characters.
	//
	// example:
	//
	// 0a1b************************************************************************c2d3
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The product code used to filter Alibaba Cloud services. The match is case-insensitive.
	//
	// example:
	//
	// ecs
	ProductCode *string `json:"productCode,omitempty" xml:"productCode,omitempty"`
}

func (s DescribeProductMetaRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductMetaRequest) GoString() string {
	return s.String()
}

func (s *DescribeProductMetaRequest) GetAliyunLang() *string {
	return s.AliyunLang
}

func (s *DescribeProductMetaRequest) GetCategory() *string {
	return s.Category
}

func (s *DescribeProductMetaRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeProductMetaRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *DescribeProductMetaRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeProductMetaRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *DescribeProductMetaRequest) SetAliyunLang(v string) *DescribeProductMetaRequest {
	s.AliyunLang = &v
	return s
}

func (s *DescribeProductMetaRequest) SetCategory(v string) *DescribeProductMetaRequest {
	s.Category = &v
	return s
}

func (s *DescribeProductMetaRequest) SetMaxResults(v int32) *DescribeProductMetaRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeProductMetaRequest) SetNamespace(v string) *DescribeProductMetaRequest {
	s.Namespace = &v
	return s
}

func (s *DescribeProductMetaRequest) SetNextToken(v string) *DescribeProductMetaRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeProductMetaRequest) SetProductCode(v string) *DescribeProductMetaRequest {
	s.ProductCode = &v
	return s
}

func (s *DescribeProductMetaRequest) Validate() error {
	return dara.Validate(s)
}
