// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableActiveMetricRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProduct(v string) *DisableActiveMetricRuleRequest
	GetProduct() *string
	SetRegionId(v string) *DisableActiveMetricRuleRequest
	GetRegionId() *string
}

type DisableActiveMetricRuleRequest struct {
	// The name of the Alibaba Cloud service that supports one-click alert rules. Valid values:
	//
	// 	- ecs: cloud server.
	//
	// 	- rds: ApsaraDB RDS.
	//
	// 	- slb: load balancing.
	//
	// 	- redis_standard: open-source Redis standard architecture.
	//
	// 	- redis_sharding: open-source Redis cluster architecture.
	//
	// 	- redis_splitrw: open-source Redis read/write splitting architecture.
	//
	// 	- mongodb: ApsaraDB for MongoDB (replica set).
	//
	// 	- mongodb_sharding: ApsaraDB for MongoDB (sharded cluster).
	//
	// 	- hbase: ApsaraDB for HBase.
	//
	// 	- elasticsearch: Elasticsearch.
	//
	// 	- opensearch: OpenSearch.
	//
	// This parameter is required.
	//
	// example:
	//
	// ecs
	Product  *string `json:"Product,omitempty" xml:"Product,omitempty"`
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DisableActiveMetricRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableActiveMetricRuleRequest) GoString() string {
	return s.String()
}

func (s *DisableActiveMetricRuleRequest) GetProduct() *string {
	return s.Product
}

func (s *DisableActiveMetricRuleRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DisableActiveMetricRuleRequest) SetProduct(v string) *DisableActiveMetricRuleRequest {
	s.Product = &v
	return s
}

func (s *DisableActiveMetricRuleRequest) SetRegionId(v string) *DisableActiveMetricRuleRequest {
	s.RegionId = &v
	return s
}

func (s *DisableActiveMetricRuleRequest) Validate() error {
	return dara.Validate(s)
}
