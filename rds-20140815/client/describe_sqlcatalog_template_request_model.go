// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSQLCatalogTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DescribeSQLCatalogTemplateRequest
	GetDBInstanceId() *string
	SetIncludeAnomalyEvidence(v bool) *DescribeSQLCatalogTemplateRequest
	GetIncludeAnomalyEvidence() *bool
	SetIncludeSQL(v bool) *DescribeSQLCatalogTemplateRequest
	GetIncludeSQL() *bool
	SetRegionId(v string) *DescribeSQLCatalogTemplateRequest
	GetRegionId() *string
	SetTemplateId(v string) *DescribeSQLCatalogTemplateRequest
	GetTemplateId() *string
}

type DescribeSQLCatalogTemplateRequest struct {
	// The ID of the ApsaraDB RDS instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-example
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// Specifies whether to return anomaly evidence. Default value: false.
	//
	// example:
	//
	// false
	IncludeAnomalyEvidence *bool `json:"IncludeAnomalyEvidence,omitempty" xml:"IncludeAnomalyEvidence,omitempty"`
	// Specifies whether to return the template body. Default value: false. Enable this parameter only when necessary.
	//
	// example:
	//
	// false
	IncludeSQL *bool `json:"IncludeSQL,omitempty" xml:"IncludeSQL,omitempty"`
	// The ID of the region where the instance resides. The request uses the ApsaraDB RDS endpoint of this region.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the SQL template.
	//
	// This parameter is required.
	//
	// example:
	//
	// t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s DescribeSQLCatalogTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplateRequest) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplateRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeSQLCatalogTemplateRequest) GetIncludeAnomalyEvidence() *bool {
	return s.IncludeAnomalyEvidence
}

func (s *DescribeSQLCatalogTemplateRequest) GetIncludeSQL() *bool {
	return s.IncludeSQL
}

func (s *DescribeSQLCatalogTemplateRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeSQLCatalogTemplateRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *DescribeSQLCatalogTemplateRequest) SetDBInstanceId(v string) *DescribeSQLCatalogTemplateRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeSQLCatalogTemplateRequest) SetIncludeAnomalyEvidence(v bool) *DescribeSQLCatalogTemplateRequest {
	s.IncludeAnomalyEvidence = &v
	return s
}

func (s *DescribeSQLCatalogTemplateRequest) SetIncludeSQL(v bool) *DescribeSQLCatalogTemplateRequest {
	s.IncludeSQL = &v
	return s
}

func (s *DescribeSQLCatalogTemplateRequest) SetRegionId(v string) *DescribeSQLCatalogTemplateRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeSQLCatalogTemplateRequest) SetTemplateId(v string) *DescribeSQLCatalogTemplateRequest {
	s.TemplateId = &v
	return s
}

func (s *DescribeSQLCatalogTemplateRequest) Validate() error {
	return dara.Validate(s)
}
