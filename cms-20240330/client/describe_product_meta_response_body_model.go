// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProductMetaResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *DescribeProductMetaResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeProductMetaResponseBody
	GetNextToken() *string
	SetProductCodes(v []*DescribeProductMetaResponseBodyProductCodes) *DescribeProductMetaResponseBody
	GetProductCodes() []*DescribeProductMetaResponseBodyProductCodes
	SetRequestId(v string) *DescribeProductMetaResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *DescribeProductMetaResponseBody
	GetTotalCount() *int64
}

type DescribeProductMetaResponseBody struct {
	// The actual maximum number of products per page used in this query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. If more results are available, you can pass this value as is to the nextToken parameter in the next request. Asterisks in the example indicate masked characters.
	//
	// example:
	//
	// 0a1b************************************************************************c2d3
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The list of Alibaba Cloud service metadata on the current page. Each entry aggregates metrics, system events, and inspection metadata by product code.
	ProductCodes []*DescribeProductMetaResponseBodyProductCodes `json:"productCodes,omitempty" xml:"productCodes,omitempty" type:"Repeated"`
	// Id of the request
	//
	// example:
	//
	// 3A6C9D71-4E20-5A83-8C42-0B792D6EF314
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of Alibaba Cloud services that meet the filter conditions, counted by product.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s DescribeProductMetaResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductMetaResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeProductMetaResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeProductMetaResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeProductMetaResponseBody) GetProductCodes() []*DescribeProductMetaResponseBodyProductCodes {
	return s.ProductCodes
}

func (s *DescribeProductMetaResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeProductMetaResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeProductMetaResponseBody) SetMaxResults(v int32) *DescribeProductMetaResponseBody {
	s.MaxResults = &v
	return s
}

func (s *DescribeProductMetaResponseBody) SetNextToken(v string) *DescribeProductMetaResponseBody {
	s.NextToken = &v
	return s
}

func (s *DescribeProductMetaResponseBody) SetProductCodes(v []*DescribeProductMetaResponseBodyProductCodes) *DescribeProductMetaResponseBody {
	s.ProductCodes = v
	return s
}

func (s *DescribeProductMetaResponseBody) SetRequestId(v string) *DescribeProductMetaResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeProductMetaResponseBody) SetTotalCount(v int64) *DescribeProductMetaResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeProductMetaResponseBody) Validate() error {
	if s.ProductCodes != nil {
		for _, item := range s.ProductCodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeProductMetaResponseBodyProductCodes struct {
	// The system event metadata of the Alibaba Cloud service.
	EventMeta *DescribeProductMetaResponseBodyProductCodesEventMeta `json:"eventMeta,omitempty" xml:"eventMeta,omitempty" type:"Struct"`
	// The inspection metadata of the Alibaba Cloud service.
	InspectionMeta *DescribeProductMetaResponseBodyProductCodesInspectionMeta `json:"inspectionMeta,omitempty" xml:"inspectionMeta,omitempty" type:"Struct"`
	// The metric metadata of the Alibaba Cloud service, organized by metric namespace.
	MetricMeta *DescribeProductMetaResponseBodyProductCodesMetricMeta `json:"metricMeta,omitempty" xml:"metricMeta,omitempty" type:"Struct"`
	// The product code of the Alibaba Cloud service for which metrics, system events, and inspection metadata are aggregated.
	//
	// example:
	//
	// ecs
	ProductCode *string `json:"productCode,omitempty" xml:"productCode,omitempty"`
}

func (s DescribeProductMetaResponseBodyProductCodes) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductMetaResponseBodyProductCodes) GoString() string {
	return s.String()
}

func (s *DescribeProductMetaResponseBodyProductCodes) GetEventMeta() *DescribeProductMetaResponseBodyProductCodesEventMeta {
	return s.EventMeta
}

func (s *DescribeProductMetaResponseBodyProductCodes) GetInspectionMeta() *DescribeProductMetaResponseBodyProductCodesInspectionMeta {
	return s.InspectionMeta
}

func (s *DescribeProductMetaResponseBodyProductCodes) GetMetricMeta() *DescribeProductMetaResponseBodyProductCodesMetricMeta {
	return s.MetricMeta
}

func (s *DescribeProductMetaResponseBodyProductCodes) GetProductCode() *string {
	return s.ProductCode
}

func (s *DescribeProductMetaResponseBodyProductCodes) SetEventMeta(v *DescribeProductMetaResponseBodyProductCodesEventMeta) *DescribeProductMetaResponseBodyProductCodes {
	s.EventMeta = v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodes) SetInspectionMeta(v *DescribeProductMetaResponseBodyProductCodesInspectionMeta) *DescribeProductMetaResponseBodyProductCodes {
	s.InspectionMeta = v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodes) SetMetricMeta(v *DescribeProductMetaResponseBodyProductCodesMetricMeta) *DescribeProductMetaResponseBodyProductCodes {
	s.MetricMeta = v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodes) SetProductCode(v string) *DescribeProductMetaResponseBodyProductCodes {
	s.ProductCode = &v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodes) Validate() error {
	if s.EventMeta != nil {
		if err := s.EventMeta.Validate(); err != nil {
			return err
		}
	}
	if s.InspectionMeta != nil {
		if err := s.InspectionMeta.Validate(); err != nil {
			return err
		}
	}
	if s.MetricMeta != nil {
		if err := s.MetricMeta.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeProductMetaResponseBodyProductCodesEventMeta struct {
	// The list of system event products under the Alibaba Cloud service.
	Products []*DescribeProductMetaResponseBodyProductCodesEventMetaProducts `json:"products,omitempty" xml:"products,omitempty" type:"Repeated"`
}

func (s DescribeProductMetaResponseBodyProductCodesEventMeta) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductMetaResponseBodyProductCodesEventMeta) GoString() string {
	return s.String()
}

func (s *DescribeProductMetaResponseBodyProductCodesEventMeta) GetProducts() []*DescribeProductMetaResponseBodyProductCodesEventMetaProducts {
	return s.Products
}

func (s *DescribeProductMetaResponseBodyProductCodesEventMeta) SetProducts(v []*DescribeProductMetaResponseBodyProductCodesEventMetaProducts) *DescribeProductMetaResponseBodyProductCodesEventMeta {
	s.Products = v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesEventMeta) Validate() error {
	if s.Products != nil {
		for _, item := range s.Products {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeProductMetaResponseBodyProductCodesEventMetaProducts struct {
	// The description of the system event product. The language is specified by aliyunLang.
	//
	// example:
	//
	// Elastic Compute Service (ECS)
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The product identifier on the system event side.
	//
	// example:
	//
	// ECS
	Product *string `json:"product,omitempty" xml:"product,omitempty"`
}

func (s DescribeProductMetaResponseBodyProductCodesEventMetaProducts) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductMetaResponseBodyProductCodesEventMetaProducts) GoString() string {
	return s.String()
}

func (s *DescribeProductMetaResponseBodyProductCodesEventMetaProducts) GetDescription() *string {
	return s.Description
}

func (s *DescribeProductMetaResponseBodyProductCodesEventMetaProducts) GetProduct() *string {
	return s.Product
}

func (s *DescribeProductMetaResponseBodyProductCodesEventMetaProducts) SetDescription(v string) *DescribeProductMetaResponseBodyProductCodesEventMetaProducts {
	s.Description = &v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesEventMetaProducts) SetProduct(v string) *DescribeProductMetaResponseBodyProductCodesEventMetaProducts {
	s.Product = &v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesEventMetaProducts) Validate() error {
	return dara.Validate(s)
}

type DescribeProductMetaResponseBodyProductCodesInspectionMeta struct {
	// The list of inspection namespace entries under the Alibaba Cloud service.
	Namespaces []*DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces `json:"namespaces,omitempty" xml:"namespaces,omitempty" type:"Repeated"`
}

func (s DescribeProductMetaResponseBodyProductCodesInspectionMeta) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductMetaResponseBodyProductCodesInspectionMeta) GoString() string {
	return s.String()
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMeta) GetNamespaces() []*DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces {
	return s.Namespaces
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMeta) SetNamespaces(v []*DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) *DescribeProductMetaResponseBodyProductCodesInspectionMeta {
	s.Namespaces = v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMeta) Validate() error {
	if s.Namespaces != nil {
		for _, item := range s.Namespaces {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces struct {
	// The inspection category code corresponding to the inspection namespace entry.
	//
	// example:
	//
	// ecs
	Category *string `json:"category,omitempty" xml:"category,omitempty"`
	// The display name of the inspection namespace entry.
	//
	// example:
	//
	// Elastic Compute Service (ECS)
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The list of entity type identifiers associated with the inspection entry.
	EntityTypes []*string `json:"entityTypes,omitempty" xml:"entityTypes,omitempty" type:"Repeated"`
	// The namespace identifier of the inspection entry.
	//
	// example:
	//
	// acs_ecs_dashboard
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The code of the Alibaba Cloud service to which the inspection namespace belongs. For example, for Elastic Compute Service (ECS), ecs is an indicative value when this field is present. The current implementation may omit this field. Read the product code from the outer productCodes[].productCode instead.
	//
	// example:
	//
	// ecs
	ProductCode *string `json:"productCode,omitempty" xml:"productCode,omitempty"`
}

func (s DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) GoString() string {
	return s.String()
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) GetCategory() *string {
	return s.Category
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) GetDisplayName() *string {
	return s.DisplayName
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) GetEntityTypes() []*string {
	return s.EntityTypes
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) GetNamespace() *string {
	return s.Namespace
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) GetProductCode() *string {
	return s.ProductCode
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) SetCategory(v string) *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces {
	s.Category = &v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) SetDisplayName(v string) *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces {
	s.DisplayName = &v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) SetEntityTypes(v []*string) *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces {
	s.EntityTypes = v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) SetNamespace(v string) *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces {
	s.Namespace = &v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) SetProductCode(v string) *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces {
	s.ProductCode = &v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesInspectionMetaNamespaces) Validate() error {
	return dara.Validate(s)
}

type DescribeProductMetaResponseBodyProductCodesMetricMeta struct {
	// The list of metric namespaces for the Alibaba Cloud service.
	Namespaces []*DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces `json:"namespaces,omitempty" xml:"namespaces,omitempty" type:"Repeated"`
}

func (s DescribeProductMetaResponseBodyProductCodesMetricMeta) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductMetaResponseBodyProductCodesMetricMeta) GoString() string {
	return s.String()
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMeta) GetNamespaces() []*DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces {
	return s.Namespaces
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMeta) SetNamespaces(v []*DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces) *DescribeProductMetaResponseBodyProductCodesMetricMeta {
	s.Namespaces = v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMeta) Validate() error {
	if s.Namespaces != nil {
		for _, item := range s.Namespaces {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces struct {
	// The list of product specification categories under the metric namespace.
	Categories []*DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories `json:"categories,omitempty" xml:"categories,omitempty" type:"Repeated"`
	// The description of the metric namespace. The language is specified by aliyunLang.
	//
	// example:
	//
	// Elastic Compute Service (ECS)
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The identifier of the metric namespace for the Alibaba Cloud service.
	//
	// example:
	//
	// acs_ecs_dashboard
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
}

func (s DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces) GoString() string {
	return s.String()
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces) GetCategories() []*DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories {
	return s.Categories
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces) GetDescription() *string {
	return s.Description
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces) GetNamespace() *string {
	return s.Namespace
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces) SetCategories(v []*DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories) *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces {
	s.Categories = v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces) SetDescription(v string) *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces {
	s.Description = &v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces) SetNamespace(v string) *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces {
	s.Namespace = &v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespaces) Validate() error {
	if s.Categories != nil {
		for _, item := range s.Categories {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories struct {
	// The product specification category code under the metric namespace.
	//
	// example:
	//
	// ecs
	Category *string `json:"category,omitempty" xml:"category,omitempty"`
	// The description of the product specification category. The language is specified by aliyunLang.
	//
	// example:
	//
	// Elastic Compute Service (ECS)
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The list of entity type identifiers associated with the metric category.
	EntityTypes []*string `json:"entityTypes,omitempty" xml:"entityTypes,omitempty" type:"Repeated"`
}

func (s DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories) GoString() string {
	return s.String()
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories) GetCategory() *string {
	return s.Category
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories) GetDescription() *string {
	return s.Description
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories) GetEntityTypes() []*string {
	return s.EntityTypes
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories) SetCategory(v string) *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories {
	s.Category = &v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories) SetDescription(v string) *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories {
	s.Description = &v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories) SetEntityTypes(v []*string) *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories {
	s.EntityTypes = v
	return s
}

func (s *DescribeProductMetaResponseBodyProductCodesMetricMetaNamespacesCategories) Validate() error {
	return dara.Validate(s)
}
